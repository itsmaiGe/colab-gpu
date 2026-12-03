// Renders the management panel (panel_ui.go) with fake data and writes screenshots,
// so UI changes can be reviewed and compared pixel by pixel. Development only; not shipped.
//
//   node scripts/panel-check.mjs <outDir> [--cpa management.html] [--compare <oldDir>] [--data <dir>]
//
// --cpa      a saved copy of CPA's /management.html; its stylesheets are applied the same way
//            the embedded panel adopts them. Without it the panel's own fallback styles are used.
// --compare  lists screenshots that visibly differ from an earlier run in <oldDir>.
// --data     README mode: renders <dir>/status.json + usage.json (saved from the live management
//            API) as panel-light.webp / panel-dark.webp. Drop "ccu" and "logs" from status.json first.
// Needs playwright + pngjs and a local Chrome; set NODE_MODULES to the node_modules holding them.
import { createRequire } from 'node:module';
import { readFileSync, writeFileSync, mkdirSync, existsSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const require = createRequire(process.env.NODE_MODULES ? join(process.env.NODE_MODULES, 'x.js') : import.meta.url);
const { chromium } = require('playwright');

const args = process.argv.slice(2);
const opt = name => { const i = args.indexOf(name); return i >= 0 ? args.splice(i, 2)[1] : ''; };
const cpaFile = opt('--cpa'), compareDir = opt('--compare'), dataDir = opt('--data'), outDir = args[0];
if (!outDir) { console.error('usage: panel-check.mjs <outDir> [--cpa management.html] [--compare <oldDir>]'); process.exit(2); }
mkdirSync(outDir, { recursive: true });

const src = readFileSync(join(dirname(fileURLToPath(import.meta.url)), '..', 'panel_ui.go'), 'utf8');
const panel = src.slice(src.indexOf('`') + 1, src.lastIndexOf('`'));
const cpaHead = cpaFile
  ? [...readFileSync(cpaFile, 'utf8').matchAll(/<style[^>]*>[\s\S]*?<\/style>/g)].map(m => m[0]).join('\n')
  : '';

// Fixed clock so the heatmap and session times render identically on every run.
const NOW = dataDir ? new Date() : new Date('2026-12-01T12:00:00');
const at = (daysAgo, h, m) => new Date(NOW.getFullYear(), NOW.getMonth(), NOW.getDate() - daysAgo, h, m).toISOString();
const pad = n => String(n).padStart(2, '0');

function usage(withSessions) {
  const daily = [];
  for (let i = 52 * 7 + NOW.getDay(); i >= 0; i--) {
    const d = new Date(NOW.getFullYear(), NOW.getMonth(), NOW.getDate() - i);
    const cu = withSessions && i < 120 && (i * 7) % 5 < 2 ? ((i * 13) % 9) * 0.7 : 0;
    daily.push({ date: `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`, cu, sessions: cu ? 1 : 0, duration_sec: cu ? 3600 : 0 });
  }
  const sessions = !withSessions ? [] : [
    { id: 's1', started_at: at(0, 9, 12), ended_at: at(0, 11, 40), duration_sec: 8880, gpu: 'A100', device_name: 'NVIDIA A100-SXM4-40GB', models: ['Qwen/Qwen3-32B-AWQ'], cu_used: 30.42, stop_reason: 'idle timeout' },
    { id: 's2', started_at: at(1, 20, 5), ended_at: at(1, 20, 48), duration_sec: 2580, gpu: 'L4', device_name: 'NVIDIA L4', models: ['google/gemma-3-12b-it'], cu_used: 1.24, stop_reason: 'manual stop' },
    { id: 's3', started_at: at(3, 14, 30), ended_at: at(3, 18, 2), duration_sec: 12720, gpu: 'H100', device_name: 'NVIDIA H100 80GB HBM3', models: ['deepseek-ai/DeepSeek-R1-Distill-Llama-70B', 'BAAI/bge-m3'], cu_used: 64.8, estimated: true, stop_reason: 'remote VM terminated' },
    { id: 's4', started_at: at(6, 8, 0), ended_at: at(6, 8, 9), duration_sec: 540, gpu: 'T4', device_name: 'Tesla T4', models: [], cu_used: 0.18, stop_reason: 'plugin shutdown' },
  ];
  const total = sessions.reduce((a, s) => a + s.cu_used, 0);
  return { days: 365, today_cu: withSessions ? 30.42 : 0, range_cu: total, total_cu: total, session_count: sessions.length, total_sessions: sessions.length, daily, sessions };
}

const LOGS = ['[12:00:01] Requesting A100 runtime…', '[12:00:19] Runtime assigned: NVIDIA A100-SXM4-40GB', '[12:00:26] SSH tunnel connected', '[12:01:40] vllm serve Qwen/Qwen3-32B-AWQ --port 8000', '[12:03:12] Model ready'];
const GPUS = [{ type: 'AUTO', label: 'Auto (G4 → A100 → H100)', revision: 1, models: [] }];
const base = { version: 'dev', authorized: true, default_idle_minutes: 30, usage_version: 1, orphan_count: 0, external_vms: 0, live_models: [], logs: [], gpus: GPUS };
let SCENES = {
  idle: { state: { ...base, phase: 'idle', authorized: false }, usage: usage(false) },
  booting: { state: { ...base, phase: 'assigning', gpu: 'A100', logs: LOGS.slice(0, 2) }, usage: usage(true) },
  ready: {
    state: { ...base, phase: 'ready', vm_running: true, model_running: true, gpu: 'A100', runner: 'vllm', model: 'Qwen/Qwen3-32B-AWQ', port: 8000,
      endpoint: 'https://example.invalid/proxy', idle_minutes: 30, idle_remaining_sec: 1500,
      hardware: { device_name: 'NVIDIA A100-SXM4-40GB', vram_used_mb: 35123, vram_total_mb: 40960, temp_c: 54, util_pct: 87 },
      live_models: [{ id: 'Qwen/Qwen3-32B-AWQ', type: 'chat' }], logs: LOGS },
    usage: usage(true),
  },
};
SCENES['ready-open'] = { ...SCENES.ready, open: true };
if (dataDir) {
  const read = f => JSON.parse(readFileSync(join(dataDir, f), 'utf8'));
  SCENES = { panel: { state: read('status.json'), usage: read('usage.json'), open: ['usageDetails'], clipTo: 'usageCard', webp: true } };
}

const browser = await chromium.launch({ channel: process.env.PW_CHANNEL || 'chrome' });
const written = [];
for (const [scene, cfg] of Object.entries(SCENES)) {
  for (const theme of ['light', 'dark']) {
    for (const lang of ['zh', 'en']) {
      const page = await browser.newPage({ viewport: { width: 900, height: 900 }, deviceScaleFactor: 2 });
      await page.clock.setFixedTime(NOW);
      await page.addInitScript(([theme, lang]) => {
        localStorage.setItem('colab_gpu_mgmt_key', 'panel-check');
        localStorage.setItem('cli-proxy-language', lang);
        localStorage.setItem('cli-proxy-theme', theme);
      }, [theme, lang]);
      await page.route('http://panel.test/**', route => {
        const u = new URL(route.request().url());
        const json = body => route.fulfill({ contentType: 'application/json', body: JSON.stringify(body) });
        if (u.pathname === '/v0/management/colab/status') return json(cfg.state);
        if (u.pathname === '/v0/management/colab/usage') return json(cfg.usage);
        if (u.pathname === '/panel.html') return route.fulfill({ contentType: 'text/html', body: panel });
        const host = `<!DOCTYPE html><html${theme === 'dark' ? ' data-theme="dark"' : ''}><head>${cpaHead}</head>`
          + '<body style="margin:0"><iframe id="p" src="/panel.html" style="border:0;width:100%;height:900px;display:block"></iframe></body></html>';
        return route.fulfill({ contentType: 'text/html', body: host });
      });
      let target;
      if (cpaFile) {
        await page.goto('http://panel.test/');
        target = page.frame({ url: /panel\.html/ });
      } else {
        await page.goto('http://panel.test/panel.html');
        target = page.mainFrame();
      }
      await page.waitForLoadState('networkidle');
      await target.waitForFunction(() => document.getElementById('phaseBadge').textContent !== '--');
      if (cfg.open) await target.evaluate(ids => document.querySelectorAll('details').forEach(d => { d.open = !ids || ids.includes(d.id); }), cfg.open === true ? null : cfg.open);
      await page.waitForTimeout(300);
      const h = await target.evaluate(() => document.documentElement.scrollHeight);
      if (cpaFile) await page.evaluate(h => { document.getElementById('p').style.height = h + 'px'; }, h);
      await page.setViewportSize({ width: 900, height: h });
      await page.waitForTimeout(200);
      const clip = cfg.clipTo && await target.evaluate(id => {
        const top = Math.max(0, Math.floor(document.querySelector('.colab-header').getBoundingClientRect().top) - 24);
        return { x: 0, y: top, width: innerWidth, height: Math.ceil(document.getElementById(id).getBoundingClientRect().bottom) + 24 - top };
      }, cfg.clipTo);
      const png = await page.screenshot({ fullPage: !clip, clip: clip || undefined, animations: 'disabled', caret: 'hide' });
      if (cfg.webp) {
        if (lang !== 'zh') { await page.close(); continue; }
        const url = await page.evaluate(async b64 => {
          const img = new Image();
          img.src = 'data:image/png;base64,' + b64;
          await img.decode();
          const c = Object.assign(document.createElement('canvas'), { width: img.width, height: img.height });
          c.getContext('2d').drawImage(img, 0, 0);
          return c.toDataURL('image/webp', 0.9);
        }, png.toString('base64'));
        const name = `${scene}-${theme}.webp`;
        writeFileSync(join(outDir, name), Buffer.from(url.split(',')[1], 'base64'));
        written.push(name);
      } else {
        const name = `${scene}-${theme}-${lang}.png`;
        writeFileSync(join(outDir, name), png);
        written.push(name);
      }
      await page.close();
    }
  }
}
await browser.close();
console.log(`wrote ${written.length} screenshots to ${outDir}`);
if (compareDir) {
  // Chrome's anti-aliasing jitters by a few levels between runs; only larger changes count.
  const { PNG } = require('pngjs');
  const changed = name => {
    if (!existsSync(join(compareDir, name))) return 'new';
    const [a, b] = [compareDir, outDir].map(d => PNG.sync.read(readFileSync(join(d, name))));
    if (a.width !== b.width || a.height !== b.height) return `size ${a.width}x${a.height} -> ${b.width}x${b.height}`;
    let n = 0;
    for (let i = 0; i < a.data.length; i += 4) {
      if (Math.max(Math.abs(a.data[i] - b.data[i]), Math.abs(a.data[i + 1] - b.data[i + 1]), Math.abs(a.data[i + 2] - b.data[i + 2])) > 24) n++;
    }
    return n ? `${n} px` : '';
  };
  const diff = written.map(n => [n, changed(n)]).filter(([, c]) => c);
  console.log(diff.length ? diff.map(([n, c]) => `changed: ${n} (${c})`).join('\n') : 'all identical');
}
