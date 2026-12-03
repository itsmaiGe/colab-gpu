package main

const panelHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Colab GPU</title>
<!-- Standalone fallback; removed once the CPA host stylesheet is adopted -->
<style id="cpa-fallback">
:root {
  --bg-secondary: #efece5;
  --bg-primary: #fbfaf6;
  --bg-tertiary: #e9e6de;
  --bg-hover: #e3dfd6;
  --text-primary: #16161a;
  --text-secondary: #4d4c52;
  --text-tertiary: #6a6970;
  --border-color: #e0dcd2;
  --border-hover: #bdb7aa;
  --primary-color: #0e3f66;
  --primary-solid: #0e3f66;
  --primary-solid-hover: #15507f;
  --primary-contrast: #fff;
  --primary-10: rgba(14, 63, 102, 0.10);
  --success-badge-bg: rgba(27, 125, 82, 0.12);
  --success-badge-text: #165f3f;
  --success-badge-border: rgba(27, 125, 82, 0.32);
  --warning-bg: rgba(180, 83, 9, 0.12);
  --warning-text: #8a4005;
  --warning-border: rgba(180, 83, 9, 0.32);
  --failure-badge-bg: rgba(196, 58, 44, 0.12);
  --failure-badge-text: #9e2e22;
  --failure-badge-border: rgba(196, 58, 44, 0.32);
  --danger-color: #c43a2c;
  --shadow: 0 1px 2px 0 rgba(22, 22, 26, 0.05);
}
[data-theme="dark"] {
  --bg-secondary: #151412;
  --bg-primary: #16171b;
  --bg-tertiary: #1f2025;
  --bg-hover: #26272e;
  --text-primary: #eeeef2;
  --text-secondary: #adaeb8;
  --text-tertiary: #858794;
  --border-color: #2a2b32;
  --border-hover: #4a4d59;
  --primary-color: #5fa8de;
  --primary-solid: #1d5f8f;
  --primary-solid-hover: #246ea4;
  --primary-contrast: #f1f7fc;
  --primary-10: rgba(95, 168, 222, 0.14);
  --success-badge-bg: rgba(63, 182, 127, 0.14);
  --success-badge-text: #73d0a4;
  --success-badge-border: rgba(63, 182, 127, 0.4);
  --warning-bg: rgba(237, 169, 58, 0.14);
  --warning-text: #f4c473;
  --warning-border: rgba(237, 169, 58, 0.4);
  --failure-badge-bg: rgba(238, 106, 88, 0.16);
  --failure-badge-text: #f59a8c;
  --failure-badge-border: rgba(238, 106, 88, 0.42);
  --danger-color: #ee6a58;
  --shadow: 0 1px 3px 0 rgba(0, 0, 0, 0.35);
}
* { box-sizing: border-box; }
body { margin: 0; background: var(--bg-secondary); color: var(--text-primary); font-family: -apple-system, BlinkMacSystemFont, "Inter", "Segoe UI", Roboto, sans-serif; font-size: 14px; line-height: 1.5; }
.main-content { display: flex; flex-direction: column; gap: 20px; padding: 28px clamp(20px, 3vw, 48px) 40px; }
.stack { display: flex; flex-direction: column; gap: 20px; }
.card { background: var(--bg-primary); border: 1px solid var(--border-color); box-shadow: var(--shadow); border-radius: 12px; padding: 22px 24px; }
.card-header { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 10px; margin-bottom: 16px; }
.card-header .title { font-size: 17px; font-weight: 700; color: var(--text-primary); }
.btn { cursor: pointer; border-radius: 8px; border: 1px solid transparent; padding: 8px 14px; font: inherit; font-weight: 600; display: inline-flex; align-items: center; justify-content: center; gap: 6px; transition: all .15s; background: var(--bg-secondary); color: var(--text-primary); }
.btn.btn-sm { padding: 6px 11px; font-size: 13px; }
.btn.btn-primary { background: var(--primary-solid); border-color: var(--primary-solid); color: var(--primary-contrast); }
.btn.btn-primary:hover:not(:disabled) { background: var(--primary-solid-hover); }
.btn.btn-secondary { background: var(--bg-tertiary); border-color: var(--border-color); color: var(--text-primary); }
.btn.btn-secondary:hover:not(:disabled) { background: var(--bg-hover); border-color: var(--border-hover); }
.btn.btn-ghost { background: transparent; color: var(--text-secondary); }
.btn.btn-ghost:hover:not(:disabled) { background: var(--bg-tertiary); color: var(--text-primary); }
.btn.btn-danger { background: var(--danger-color); border-color: var(--danger-color); color: #fff; }
.btn:disabled { opacity: .55; cursor: not-allowed; }
.input { width: 100%; border: 1px solid var(--border-color); background: var(--bg-secondary); color: var(--text-primary); border-radius: 8px; padding: 8px 12px; font: inherit; }
.input:focus { border-color: var(--primary-color); outline: none; }
.form-group { display: flex; flex-direction: column; gap: 6px; margin-bottom: 14px; }
.form-group label { font-size: 13px; font-weight: 600; color: var(--text-primary); }
.status-badge { border: 1px solid var(--border-color); border-radius: 9999px; align-items: center; gap: 6px; padding: 4px 10px; font-size: 12.5px; font-weight: 600; display: inline-flex; }
.status-badge.success { color: var(--success-badge-text); border-color: var(--success-badge-border); background: var(--success-badge-bg); }
.status-badge.warning { color: var(--warning-text); border-color: var(--warning-border); background: var(--warning-bg); }
.status-badge.error { color: var(--failure-badge-text); border-color: var(--failure-badge-border); background: var(--failure-badge-bg); }
.status-badge.muted { color: var(--text-secondary); }
.pill { display: inline-flex; align-items: center; gap: 5px; background: var(--bg-secondary); color: var(--text-secondary); border: 1px solid var(--border-color); border-radius: 9999px; padding: 3px 10px; font-size: 12px; }
.empty-state { border: 1px dashed var(--border-color); background: var(--bg-secondary); border-radius: 12px; padding: 20px 22px; display: flex; align-items: center; justify-content: space-between; gap: 16px; }
.empty-state .empty-title { color: var(--text-primary); font-weight: 700; }
.empty-state .empty-desc { color: var(--text-secondary); margin-top: 4px; font-size: 13px; }
.item-list { display: flex; flex-direction: column; gap: 8px; }
.item-row { border: 1px solid var(--border-color); background: var(--bg-primary); border-radius: 8px; display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 12px; padding: 14px 16px; }
.item-row .item-meta { display: flex; flex-direction: column; gap: 4px; min-width: 0; flex: 1 1 240px; }
.item-row .item-title { color: var(--text-primary); font-weight: 700; font-size: 13.5px; }
.item-row .item-subtitle { color: var(--text-secondary); font-size: 12.5px; }
.item-row .item-actions { display: flex; gap: 8px; flex-wrap: wrap; }
.loading-spinner { border: 2.5px solid color-mix(in srgb, currentColor 22%, transparent); border-top-color: currentColor; border-radius: 50%; width: 15px; height: 15px; animation: colabSpin .8s linear infinite; flex-shrink: 0; }
@keyframes colabSpin { to { transform: rotate(360deg); } }
.modal-overlay { position: fixed; inset: 0; z-index: 2000; background: rgba(0,0,0,.45); display: flex; align-items: center; justify-content: center; padding: 20px; }
.modal { width: 520px; max-width: 100%; background: var(--bg-primary); border: 1px solid var(--border-color); border-radius: 12px; position: relative; overflow: hidden; box-shadow: 0 12px 32px rgba(0,0,0,.22); }
.modal-close-floating { position: absolute; top: 14px; right: 14px; width: 32px; height: 32px; border: 0; border-radius: 8px; background: transparent; color: var(--text-secondary); display: inline-flex; align-items: center; justify-content: center; cursor: pointer; }
.modal-close-floating:hover { background: var(--bg-tertiary); color: var(--text-primary); }
.modal-header { display: flex; align-items: center; justify-content: space-between; padding: 16px 22px; border-bottom: 1px solid var(--border-color); }
.modal-title { margin: 0; font-size: 17px; font-weight: 700; color: var(--text-primary); }
.modal-body { padding: 20px 22px; }
.modal-footer { display: flex; justify-content: flex-end; gap: 8px; padding: 14px 22px; border-top: 1px solid var(--border-color); }
</style>
<!-- Adopt the CPA host stylesheet and theme before first paint -->
<script>
(function adoptCPAHost() {
  var fallback = document.getElementById('cpa-fallback');
  try {
    if (window.parent && window.parent !== window && window.parent.document) {
      var pDoc = window.parent.document;
      document.documentElement.classList.add('cpa-embedded');
      var nodes = pDoc.querySelectorAll('head style, head link[rel="stylesheet"]');
      var anchor = fallback.nextSibling;
      for (var i = 0; i < nodes.length; i++) {
        document.head.insertBefore(nodes[i].cloneNode(true), anchor);
      }
      if (nodes.length > 0) fallback.remove();
      var syncTheme = function() {
        var dt = pDoc.documentElement.getAttribute('data-theme');
        if (dt) document.documentElement.setAttribute('data-theme', dt);
        else document.documentElement.removeAttribute('data-theme');
      };
      syncTheme();
      new MutationObserver(syncTheme).observe(pDoc.documentElement, {
        attributes: true,
        attributeFilter: ['data-theme']
      });
      // Measure CPA's floating header so the panel never slides under it
      var syncOffset = function() {
        var top = 70;
        var hdr = pDoc.querySelector('.main-header .header-actions') || pDoc.querySelector('.main-header');
        if (hdr) {
          var rect = hdr.getBoundingClientRect();
          if (rect.bottom > 0) top = Math.max(70, Math.ceil(rect.bottom));
        }
        document.documentElement.style.setProperty('--colab-top-offset', top + 'px');
      };
      syncOffset();
      window.addEventListener('resize', syncOffset);
      return;
    }
  } catch (e) {}
  try {
    var raw = localStorage.getItem('cli-proxy-theme') || '';
    if (raw.indexOf('dark') !== -1 || (!raw && window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches)) {
      document.documentElement.setAttribute('data-theme', 'dark');
    }
  } catch (e) {}
})();
</script>
<!-- Plugin layout; base components come from CPA's stylesheet -->
<style id="colab-layout">
html { height: auto !important; min-height: 100%; overflow-y: auto !important; }
body { height: auto !important; min-height: 100vh !important; overflow: visible !important; }
.colab-shell { width: 100%; max-width: 920px; margin: 0 auto; overflow: visible !important; }
html.cpa-embedded .colab-shell { padding-top: var(--colab-top-offset, 76px) !important; }
.colab-header { display: flex; flex-direction: column; gap: 10px; }
.colab-title-row { display: flex; align-items: center; flex-wrap: wrap; gap: 10px; }
.colab-title-row h1 { margin: 0; font-size: 28px; font-weight: 700; letter-spacing: -0.02em; line-height: 1.15; color: var(--text-primary); }
.colab-title-row .status-badge { margin-bottom: 0 !important; }
.colab-toolbar { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
.colab-mono { font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace !important; }
.colab-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 14px; }
@media (max-width: 640px) { .colab-grid { grid-template-columns: 1fr; } }
.colab-input { height: 38px !important; padding: 0 12px !important; font-size: 13.5px !important; }
/* Button + floating menu dropdown (a native select draws double arrows in Chromium) */
.colab-dropdown { position: relative; width: 100%; }
.colab-dropdown-trigger { width: 100%; height: 38px !important; padding: 0 12px !important; font-size: 13.5px !important; font-weight: 500; display: flex; align-items: center; justify-content: space-between; gap: 8px; text-align: left; cursor: pointer; }
.colab-dropdown-trigger span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.colab-dropdown-chevron { width: 15px; height: 15px; color: var(--text-secondary); flex-shrink: 0; transition: transform .15s; }
.colab-dropdown.open .colab-dropdown-chevron { transform: rotate(180deg); }
.colab-dropdown-menu { position: absolute; top: calc(100% + 6px); left: 0; right: 0; z-index: 1200; background: var(--floating-surface, var(--bg-primary)); border: 1px solid var(--border-color); border-radius: 10px; box-shadow: var(--floating-shadow, 0 12px 28px rgba(0,0,0,.14)); padding: 5px; display: flex; flex-direction: column; gap: 2px; max-height: 340px; overflow-y: auto; }
.colab-dropdown-item { width: 100%; border: 0; background: transparent; color: var(--text-primary); font: inherit; font-size: 13px; font-weight: 500; padding: 8px 10px; border-radius: 7px; text-align: left; cursor: pointer; transition: background .12s; }
.colab-dropdown-item:hover { background: var(--bg-hover, var(--bg-tertiary)); }
.colab-dropdown-item.selected { background: var(--primary-10, var(--bg-tertiary)); color: var(--primary-color); font-weight: 600; }
/* Matches CPA's <Modal width={520}> contract */
.colab-modal { width: 520px !important; max-width: 100% !important; }
.colab-runner-bar { display: flex; flex-wrap: wrap; gap: 8px; }
/* The only collapsible: CPA's Collapsible (bordered box, chevron on the right). Any
   <details class="colab-collapsible"> gets it; the first element after <summary> is the body. */
.colab-collapsible { border: 1px solid var(--border-color); border-radius: var(--radius-md, 8px); background: var(--bg-primary); overflow: hidden; }
.colab-collapsible > summary { display: flex; justify-content: space-between; align-items: center; gap: 12px; padding: 10px 14px; font-size: 13px; font-weight: 500; color: var(--text-primary); cursor: pointer; user-select: none; list-style: none; }
.colab-collapsible > summary::-webkit-details-marker { display: none; }
.colab-collapsible > summary:hover { background: color-mix(in srgb, var(--accent-bg, var(--bg-tertiary)) 35%, transparent); }
.colab-collapsible > summary:focus-visible { outline: 2px solid var(--primary-color); outline-offset: -2px; }
.colab-collapsible > summary::after { content: ""; width: 16px; height: 16px; flex-shrink: 0; background: var(--muted-foreground, var(--text-secondary)); transition: transform .2s ease-out;
  mask: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' stroke='black' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='m6 9 6 6 6-6'/%3E%3C/svg%3E") center / contain no-repeat; }
.colab-collapsible[open] > summary::after { transform: rotate(180deg); }
.colab-collapsible > summary + * { border-top: 1px solid var(--border-color); }
.colab-collapsible-body { padding: 14px; }
/* A whole card can be the collapsible; its summary is then the card header. */
.card.colab-collapsible { padding: 0; border-radius: 12px; }
.card.colab-collapsible > summary { margin: 0; padding: 18px 24px; }
.colab-foot { margin-top: 16px; padding-top: 14px; border-top: 1px solid var(--border-color); display: flex; justify-content: flex-end; align-items: center; gap: 10px; }
.colab-pills { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 4px; }
.colab-log { margin: 0; padding: 12px 24px; background: var(--bg-secondary); font-size: 12px; line-height: 1.55; max-height: 240px; overflow-y: auto; white-space: pre-wrap; word-break: break-word; color: var(--text-secondary); }
.colab-link { margin: 10px 0; padding: 10px 12px; border-radius: 8px; background: var(--bg-secondary); border: 1px solid var(--border-color); font-size: 12px; word-break: break-all; }
.colab-link a { color: var(--primary-color); text-decoration: none; }
.colab-link a:hover { text-decoration: underline; }
.colab-toast { position: fixed; bottom: 22px; right: 22px; max-width: min(460px, calc(100vw - 44px)); padding: 10px 14px; border-radius: 8px; background: var(--text-primary); color: var(--bg-primary); font-size: 13px; font-weight: 500; line-height: 1.45; word-break: break-word; opacity: 0; transform: translateY(6px); pointer-events: none; transition: opacity .18s, transform .18s; z-index: 2500; }
.colab-toast.show { opacity: 1; transform: translateY(0); }
/* Compute Units heatmap */
:root {
  --colab-hm-0: #e7e5de;
  --colab-hm-border: rgba(27, 31, 35, 0.08);
  --colab-hm-1: #9be9a8;
  --colab-hm-2: #40c463;
  --colab-hm-3: #30a14e;
  --colab-hm-4: #216e39;
}
[data-theme="dark"] {
  --colab-hm-0: #232732;
  --colab-hm-border: rgba(255, 255, 255, 0.06);
  --colab-hm-1: #0e4429;
  --colab-hm-2: #006d32;
  --colab-hm-3: #26a641;
  --colab-hm-4: #39d353;
}
.colab-chart-wrap { position: relative; margin: 14px 0 6px; padding: 0; width: 100%; }
.colab-chart-svg { display: block; overflow: visible; }
.colab-hm-cell { transition: filter .12s, stroke .12s; }
.colab-hm-cell:hover { stroke: var(--text-primary) !important; stroke-width: 1.5 !important; filter: brightness(1.06); }
.colab-hm-cell.has-data { cursor: pointer; }
.colab-hm-cell.selected { stroke: var(--primary-color) !important; stroke-width: 2 !important; }
.colab-chart-tip { position: absolute; pointer-events: none; padding: 6px 10px; border-radius: 8px; background: var(--text-primary); color: var(--bg-primary); font-size: 12px; font-weight: 500; white-space: nowrap; transform: translate(-50%, -100%); margin-top: -10px; opacity: 0; transition: opacity .12s; z-index: 20; box-shadow: 0 6px 18px rgba(0, 0, 0, 0.22); }
.colab-chart-tip.show { opacity: 1; }
/* Session history under the heatmap: a header per day, one line per session, columns aligned */
.colab-sessions-head { display: flex; justify-content: space-between; align-items: center; min-height: 30px; margin: 12px 0 8px; font-size: 13px; font-weight: 600; color: var(--text-primary); }
.colab-sessions { display: grid; grid-template-columns: auto minmax(0, 1fr) auto auto; column-gap: 16px; border: 1px solid var(--border-color); border-radius: var(--radius-md, 8px); overflow: hidden; font-size: 12.5px; font-variant-numeric: tabular-nums; color: var(--text-secondary); }
.colab-sessions > * { grid-column: 1 / -1; padding: 8px 14px; }
.colab-sessions > * + * { border-top: 1px solid var(--border-color); }
.colab-session { display: grid; grid-template-columns: subgrid; align-items: baseline; }
.colab-session-day { display: flex; justify-content: space-between; padding-block: 6px; background: var(--bg-secondary); font-size: 12px; font-weight: 600; }
.colab-session-title { color: var(--text-primary); font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.colab-session-cu { color: var(--text-primary); font-weight: 600; text-align: right; }
.colab-sessions-foot { display: flex; justify-content: center; margin-top: 10px; }
@media (max-width: 640px) {
  .colab-sessions { display: block; }
  .colab-session { display: flex; flex-wrap: wrap; gap: 2px 12px; }
  .colab-session-title { order: -1; flex-basis: 100%; }
}
.colab-hidden { display: none !important; }
</style>
</head>
<body>
<main class="main-content colab-shell">
  <div class="stack">
    <header class="colab-header">
      <div class="colab-title-row">
        <h1>Colab GPU</h1>
        <span id="phaseBadge" class="status-badge muted">--</span>
        <span id="cuPill" class="pill colab-mono colab-hidden"></span>
        <span id="extPill" class="pill colab-hidden"></span>
      </div>
      <div class="colab-toolbar">
        <button type="button" id="btnOAuth" class="btn btn-secondary btn-sm" onclick="openOAuthModal()">OAuth</button>
        <button type="button" id="btnKey" data-i18n="key" class="btn btn-secondary btn-sm" onclick="openKeyModal()"></button>
        <button type="button" id="btnCleanup" class="btn btn-ghost btn-sm" onclick="cleanupOrphans()"></button>
      </div>
    </header>

    <!-- Stage 1: GPU instance -->
    <section class="card">
      <div class="card-header">
        <span data-i18n="vmCard" class="title"></span>
        <div class="item-actions">
          <button type="button" id="btnCancelVm" data-i18n="cancelVm" class="btn btn-danger btn-sm colab-hidden" onclick="stopVM()"></button>
          <button type="button" id="btnStopVm" data-i18n="stopVm" class="btn btn-danger btn-sm colab-hidden" onclick="stopVM()"></button>
        </div>
      </div>

      <div id="vmForm">
        <div class="colab-grid">
          <div class="form-group" style="margin-bottom:0">
            <label data-i18n="gpu"></label>
            <div id="gpuDropdown" class="colab-dropdown">
              <input id="gpuSelect" type="hidden" value="AUTO">
              <button type="button" id="gpuTrigger" class="input colab-dropdown-trigger" aria-haspopup="listbox" aria-expanded="false" onclick="toggleDropdown('gpuDropdown')">
                <span id="gpuTriggerLabel">Auto (G4 → A100 → H100)</span>
                <svg class="colab-dropdown-chevron" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg>
              </button>
              <div id="gpuMenu" class="colab-dropdown-menu colab-hidden" role="listbox"></div>
            </div>
          </div>
          <div class="form-group" style="margin-bottom:0">
            <label data-i18n="idleMin" for="idleInput"></label>
            <input id="idleInput" class="input colab-input colab-mono" type="number" min="0" max="720" value="">
          </div>
        </div>
        <div class="colab-foot">
          <button type="button" id="btnStartVm" data-i18n="startVm" class="btn btn-primary" onclick="startVM()"></button>
        </div>
      </div>

      <div id="vmBootRow" class="item-row colab-hidden">
        <div class="item-meta">
          <div class="item-title" style="display:flex;align-items:center;gap:8px">
            <span class="loading-spinner" aria-hidden="true"></span>
            <span id="vmBootText"></span>
          </div>
          <div id="vmBootSub" class="item-subtitle"></div>
        </div>
      </div>

      <div id="vmActiveRow" class="item-row colab-hidden">
        <div class="item-meta">
          <div id="vmHwName" class="item-title">--</div>
          <div id="vmHwEndpoint" class="item-subtitle"></div>
          <div id="vmHwPills" class="colab-pills"></div>
        </div>
      </div>
    </section>

    <!-- Stage 2: model service (load / hot-switch / unload on the live VM) -->
    <section class="card">
      <div class="card-header">
        <span data-i18n="modelCard" class="title"></span>
        <div id="modelHeaderActions" class="item-actions colab-hidden">
          <button type="button" id="btnSyncModels" data-i18n="resync" class="btn btn-secondary btn-sm" onclick="syncModels()"></button>
          <button type="button" id="btnStopModel" data-i18n="unloadModel" class="btn btn-danger btn-sm" onclick="stopModel()"></button>
        </div>
      </div>

      <div id="modelEmpty" class="empty-state">
        <div class="empty-content">
          <div>
            <div data-i18n="modelEmptyTitle" class="empty-title"></div>
            <div data-i18n="modelEmptyDesc" class="empty-desc"></div>
          </div>
        </div>
      </div>

      <div id="modelActiveArea" class="colab-hidden">
        <div id="liveModelsList" class="item-list colab-hidden" style="margin-bottom:16px"></div>

        <div id="modelLoadingRow" class="item-row colab-hidden" style="margin-bottom:16px">
          <div class="item-meta">
            <div class="item-title" style="display:flex;align-items:center;gap:8px">
              <span class="loading-spinner" aria-hidden="true"></span>
              <span id="modelLoadingText"></span>
            </div>
            <div id="modelLoadingSub" class="item-subtitle"></div>
          </div>
          <div class="item-actions">
            <button type="button" id="btnCancelModel" data-i18n="cancelModel" class="btn btn-danger btn-sm" onclick="stopModel()"></button>
          </div>
        </div>

        <div id="modelForm">
          <div class="form-group">
            <label data-i18n="runner"></label>
            <div class="colab-runner-bar" role="tablist">
              <button type="button" data-runner="vllm" class="btn btn-sm btn-primary" onclick="setRunner('vllm')">vLLM</button>
              <button type="button" data-runner="sglang" class="btn btn-sm btn-secondary" onclick="setRunner('sglang')">SGLang</button>
              <button type="button" data-runner="ollama" class="btn btn-sm btn-secondary" onclick="setRunner('ollama')">Ollama</button>
              <button type="button" data-runner="custom" class="btn btn-sm btn-secondary" onclick="setRunner('custom')">Custom</button>
            </div>
          </div>

          <div id="stdFields" class="form-group">
            <label data-i18n="model" for="modelInput"></label>
            <input id="modelInput" class="input colab-input colab-mono" type="text" autocomplete="off">
          </div>

          <div id="customFields" class="colab-hidden">
            <div class="form-group">
              <label data-i18n="cmd" for="cmdInput"></label>
              <input id="cmdInput" class="input colab-input colab-mono" type="text" autocomplete="off">
            </div>
            <div class="form-group">
              <label data-i18n="customModel" for="customModelInput"></label>
              <input id="customModelInput" class="input colab-input colab-mono" type="text" autocomplete="off">
            </div>
          </div>

          <details id="advDetails" class="colab-collapsible">
            <summary><span data-i18n="adv"></span></summary>
            <div class="colab-collapsible-body colab-grid">
              <div class="form-group" style="margin-bottom:0">
                <label data-i18n="port" for="portInput"></label>
                <input id="portInput" class="input colab-input colab-mono" type="number" min="1" max="65535" value="8000">
              </div>
              <div class="form-group" style="margin-bottom:0">
                <label data-i18n="modality"></label>
                <div id="modalityDropdown" class="colab-dropdown">
                  <input id="modalitySelect" type="hidden" value="chat">
                  <button type="button" id="modalityTrigger" class="input colab-dropdown-trigger" aria-haspopup="listbox" aria-expanded="false" onclick="toggleDropdown('modalityDropdown')">
                    <span id="modalityTriggerLabel">Chat / LLM (OpenAI)</span>
                    <svg class="colab-dropdown-chevron" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg>
                  </button>
                  <div id="modalityMenu" class="colab-dropdown-menu colab-hidden" role="listbox"></div>
                </div>
              </div>
              <div id="extraArgsField" class="form-group" style="margin-bottom:0">
                <label data-i18n="extraArgs" for="extraArgsInput"></label>
                <input id="extraArgsInput" class="input colab-input colab-mono" type="text" autocomplete="off" placeholder="--max-model-len 65536">
              </div>
              <div class="form-group" style="margin-bottom:0">
                <label data-i18n="hfToken" for="hfTokenInput"></label>
                <input id="hfTokenInput" class="input colab-input colab-mono" type="password" autocomplete="off" placeholder="hf_... (optional)">
              </div>
            </div>
          </details>

          <div class="colab-foot">
            <button type="button" id="btnStartModel" class="btn btn-primary" onclick="startModel()"></button>
          </div>
        </div>
      </div>
    </section>

    <!-- Compute Units usage -->
    <section id="usageCard" class="card">
      <div class="card-header">
        <span data-i18n="usageCard" class="title"></span>
        <div id="usagePills" class="colab-pills" style="margin-top:0"></div>
      </div>
      <div id="usageChartWrap" class="colab-chart-wrap">
        <svg id="usageChart" class="colab-chart-svg" role="img" aria-label="Daily Compute Units Activity"></svg>
        <div id="usageTip" class="colab-chart-tip colab-mono"></div>
      </div>
      <div id="usageList" class="colab-hidden">
        <div class="colab-sessions-head">
          <span data-i18n="usageDetails"></span>
          <button type="button" id="btnUsageAll" data-i18n="showAll" class="btn btn-ghost btn-sm colab-hidden" onclick="selectUsageDate('')"></button>
        </div>
        <div id="usageSessions" class="colab-sessions"></div>
        <div id="usageOlder" class="colab-sessions-foot colab-hidden">
          <button type="button" id="btnUsageOlder" data-i18n="olderUsage" class="btn btn-secondary btn-sm" onclick="fetchUsage(true)"></button>
        </div>
      </div>
    </section>

    <!-- Logs (hidden when empty) -->
    <details id="logsCard" class="card colab-collapsible colab-hidden">
      <summary class="card-header"><span data-i18n="logs" class="title"></span></summary>
      <pre id="logBox" class="colab-log colab-mono"></pre>
    </details>
  </div>
</main>

<!-- Modals (520px, like CPA's <Modal width={520}>) -->
<div id="oauthModal" class="modal-overlay colab-hidden" onclick="if(event.target===this)closeModal('oauthModal')">
  <div class="modal colab-modal" role="dialog" aria-modal="true">
    <button type="button" class="modal-close-floating" onclick="closeModal('oauthModal')" aria-label="Close">
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>
    </button>
    <div class="modal-header">
      <h2 class="modal-title">Google Colab OAuth</h2>
    </div>
    <div class="modal-body">
      <div style="display:flex;gap:8px;margin-bottom:14px">
        <button type="button" id="btnGenAuth" data-i18n="genAuth" class="btn btn-primary btn-sm" style="flex:1" onclick="startOAuth()"></button>
        <button type="button" id="btnDisconnect" data-i18n="disconnect" class="btn btn-ghost btn-sm colab-hidden" style="color:var(--danger-color)" onclick="disconnectOAuth()"></button>
      </div>
      <div id="oauthLinkBox" class="colab-link colab-mono colab-hidden"></div>
      <div class="form-group" style="margin-bottom:0">
        <label data-i18n="oauthCode" for="oauthCodeInput"></label>
        <input id="oauthCodeInput" class="input colab-input colab-mono" type="text" autocomplete="off" placeholder="4/0A...">
      </div>
    </div>
    <div class="modal-footer">
      <button type="button" class="btn btn-secondary btn-sm" onclick="closeModal('oauthModal')" data-i18n="cancel"></button>
      <button type="button" class="btn btn-primary btn-sm" onclick="exchangeOAuth()" id="btnOauthSubmit" data-i18n="submit"></button>
    </div>
  </div>
</div>

<div id="keyModal" class="modal-overlay colab-hidden" onclick="if(event.target===this)closeModal('keyModal')">
  <div class="modal colab-modal" role="dialog" aria-modal="true">
    <button type="button" class="modal-close-floating" onclick="closeModal('keyModal')" aria-label="Close">
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>
    </button>
    <div class="modal-header">
      <h2 data-i18n="mgmtKeyTitle" class="modal-title"></h2>
    </div>
    <div class="modal-body">
      <div class="form-group" style="margin-bottom:0">
        <label data-i18n="mgmtKeyLabel" for="mgmtKeyInput"></label>
        <input id="mgmtKeyInput" class="input colab-input colab-mono" type="password" autocomplete="off">
      </div>
    </div>
    <div class="modal-footer">
      <button type="button" class="btn btn-secondary btn-sm" onclick="closeModal('keyModal')" data-i18n="cancel"></button>
      <button type="button" class="btn btn-primary btn-sm" onclick="saveMgmtKey()" data-i18n="save"></button>
    </div>
  </div>
</div>

<div id="toast" class="colab-toast"></div>

<script>
const DEFAULT_GPUS = [
  { id: 'AUTO', label: 'Auto (G4 → A100 → H100)' },
  { id: 'G4', label: 'G4 · 96 GB (RTX PRO 6000)' },
  { id: 'A100_HM', label: 'A100 High-RAM · 80 GB' },
  { id: 'A100', label: 'A100 · 40–80 GB' },
  { id: 'H100', label: 'H100 · 80 GB' },
  { id: 'L4', label: 'L4 · 24 GB' },
  { id: 'T4', label: 'T4 · 16 GB' },
  { id: 'CPU', label: 'CPU · No GPU' }
];
const MODALITY_OPTIONS = [
  { id: 'chat', label: 'Chat / LLM (OpenAI)' },
  { id: 'image', label: 'Image (/v1/images/*)' }
];
const PLACEHOLDERS = {
  vllm: 'Qwen/Qwen3-32B',
  sglang: 'deepseek-ai/DeepSeek-R1-Distill-Qwen-32B',
  ollama: 'gemma3:27b',
  custom: 'python3 -m your_server --host 127.0.0.1 --port 8000'
};

const I18N = {
  zh: {
    key: '密钥', cleanup: '清理残留',
    vmCard: 'GPU 实例', modelCard: '模型服务',
    gpu: '显卡', idleMin: '闲置关机 (分钟, 0=关闭)',
    startVm: '启动实例', cancelVm: '取消启动', stopVm: '关闭实例',
    vmAssigning: '正在向 Google Colab 申请显卡...',
    vmConnecting: '正在建立加密 SSH 隧道并探测显存...',
    vmStopping: '正在关闭实例并释放算力...',
    modelEmptyTitle: '请先启动 GPU 实例',
    modelEmptyDesc: '开机确认抢到的显卡与显存后再加载模型；运行中可随时热切换模型，无需重新抢卡。',
    runner: '引擎', model: '模型 ID', cmd: '启动命令', customModel: '模型名（留空自动探测）',
    modality: '接口类型', adv: '高级选项', port: '本地端口',
    extraArgs: '附加参数', hfToken: 'HF Token (仅本次生效)',
    loadModel: '加载模型', switchModel: '切换模型', unloadModel: '卸载模型',
    cancelModel: '取消加载', resync: '重新探测',
    modelLoading: '正在启动引擎并加载模型权重...',
    logs: '运行日志', save: '保存', cancel: '取消',
    mgmtKeyTitle: 'CPA 管理密钥', mgmtKeyLabel: 'Management Key（仅存本地浏览器；登录 CPA 时勾选「记住密码」可自动使用）',
    genAuth: '生成 Google 授权链接', disconnect: '断开授权', oauthCode: '粘贴授权码',
    submit: '验证并连接', copied: '已复制', copyId: '复制模型名',
    oauthConnected: 'OAuth · 已连接', oauthMissing: 'OAuth · 未连接',
    usageCard: '算力消耗',
    usageToday: v => '今日 ' + v + ' CU',
    usageTotal: v => '累计 ' + v + ' CU',
    usageRuns: n => '开机 ' + n + ' 次',
    externalVms: n => '账号内另有 ' + n + ' 个非本插件实例',
    pendingRelease: n => '待释放 ' + n,
    usageDetails: '消耗明细',
    showAll: '显示全部',
    dayLabel: d => (d.getMonth() + 1) + '月' + d.getDate() + '日 周' + '日一二三四五六'[d.getDay()],
    olderUsage: '加载更早',
    hmMonths: ['1月','2月','3月','4月','5月','6月','7月','8月','9月','10月','11月','12月'],
    hmDays: { 1: '一', 3: '三', 5: '五' },
    noModelLoaded: '未加载模型',
    noComputeUnits: 'Colab 计算单元余额为 0，已取消开机。请先购买计算单元再开机。',
    stopReasons: { 'manual stop': '手动关机', 'idle timeout': '闲置自动关机', 'plugin shutdown': '插件重启', 'remote VM terminated': '远端回收' },
    phases: {
      idle: '已关机', assigning: '抢卡中', connecting: 'SSH 连接中',
      online: '已开机 · 待加载模型', loading_model: '加载模型中',
      ready: '服务运行中', stopping: '关机中'
    },
    idleLeft: m => '闲置 ' + m + 'm 后关机',
    needKey: '请先点「密钥」填写 CPA 管理密钥',
    needModel: '请填写模型 ID', needCmd: '请填写启动命令',
    cleaned: n => n > 0 ? ('已清理 ' + n + ' 个残留实例') : '无残留实例',
    synced: '已同步实时模型',
    oauthReady: '已连接 Google Colab', oauthDisconnected: '已断开授权'
  },
  en: {
    key: 'Key', cleanup: 'Cleanup Orphans',
    vmCard: 'GPU Instance', modelCard: 'Model Service',
    gpu: 'GPU', idleMin: 'Idle Auto-Stop (min, 0=off)',
    startVm: 'Start Instance', cancelVm: 'Cancel', stopVm: 'Stop Instance',
    vmAssigning: 'Requesting GPU allocation from Google Colab...',
    vmConnecting: 'Opening encrypted SSH tunnel and probing hardware...',
    vmStopping: 'Stopping instance and releasing GPU...',
    modelEmptyTitle: 'Start a GPU instance first',
    modelEmptyDesc: 'Confirm the allocated GPU and VRAM before loading a model. Hot-switch models anytime without releasing your GPU.',
    runner: 'Runner', model: 'Model ID', cmd: 'Startup Command', customModel: 'Model Name (auto-detect if blank)',
    modality: 'Endpoint Type', adv: 'Advanced', port: 'Local Port',
    extraArgs: 'Extra Args', hfToken: 'HF Token (ephemeral)',
    loadModel: 'Load Model', switchModel: 'Switch Model', unloadModel: 'Unload Model',
    cancelModel: 'Cancel Load', resync: 'Resync',
    modelLoading: 'Starting engine and loading model weights...',
    logs: 'Logs', save: 'Save', cancel: 'Cancel',
    mgmtKeyTitle: 'CPA Management Key', mgmtKeyLabel: 'Management Key (stored locally; used automatically when the CPA login has "Remember password" on)',
    genAuth: 'Generate Google OAuth URL', disconnect: 'Disconnect', oauthCode: 'Authorization Code',
    submit: 'Connect', copied: 'Copied', copyId: 'Copy ID',
    oauthConnected: 'OAuth · Connected', oauthMissing: 'OAuth · Disconnected',
    usageCard: 'Compute Usage',
    usageToday: v => 'Today ' + v + ' CU',
    usageTotal: v => 'Total ' + v + ' CU',
    usageRuns: n => n + ' session(s)',
    externalVms: n => n + ' other VM(s) on this account',
    pendingRelease: n => n + ' pending release',
    usageDetails: 'Session History',
    showAll: 'Show all',
    dayLabel: d => d.toLocaleDateString('en-US', { weekday: 'short', month: 'short', day: 'numeric' }),
    olderUsage: 'Load earlier',
    hmMonths: ['Jan','Feb','Mar','Apr','May','Jun','Jul','Aug','Sep','Oct','Nov','Dec'],
    hmDays: { 1: 'Mon', 3: 'Wed', 5: 'Fri' },
    noModelLoaded: 'No model loaded',
    noComputeUnits: 'Colab Compute Units balance is 0, so the GPU was not started. Buy more units first.',
    stopReasons: { 'manual stop': 'Manual stop', 'idle timeout': 'Idle auto-stop', 'plugin shutdown': 'Plugin shutdown', 'remote VM terminated': 'Remote terminated' },
    phases: {
      idle: 'Stopped', assigning: 'Allocating', connecting: 'Connecting SSH',
      online: 'Online · No Model', loading_model: 'Loading Model',
      ready: 'Serving', stopping: 'Stopping'
    },
    idleLeft: m => 'Auto-stop in ' + m + 'm',
    needKey: 'Set your CPA Management Key first',
    needModel: 'Model ID is required', needCmd: 'Startup command is required',
    cleaned: n => n > 0 ? ('Cleaned ' + n + ' orphan VM(s)') : 'No orphan VMs',
    synced: 'Live models synced',
    oauthReady: 'Connected to Google Colab', oauthDisconnected: 'Disconnected'
  }
};

const KEY_STORAGE = 'colab_gpu_mgmt_key';
let lang = detectLang();
let currentRunner = 'vllm';
let lastState = null, lastUsage = null, lastUsageVersion = -1, seenNoticeSeq = null;
let pollTimer = null, statusReqSeq = 0, usageReqSeq = 0;
let gpuOptionsSig = '', idleTouched = false;
let usageDate = ''; // heatmap day the session list is narrowed to; '' = most recent days

const $ = id => document.getElementById(id);
const show = (id, on) => $(id).classList.toggle('colab-hidden', !on);
const pad2 = n => String(n).padStart(2, '0');

function detectLang() {
  try {
    const saved = (localStorage.getItem('cli-proxy-language') || '').toLowerCase();
    if (saved.indexOf('en') !== -1) return 'en';
    if (saved.indexOf('zh') !== -1) return 'zh';
  } catch (e) {}
  return (navigator.language || '').toLowerCase().startsWith('zh') ? 'zh' : 'en';
}

function t(k) { return I18N[lang][k] || k; }

function h(tag, cls, text) {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text !== undefined) e.textContent = text;
  return e;
}

function addPill(container, text, mono) {
  container.appendChild(h('span', 'pill' + (mono ? ' colab-mono' : ''), text));
}

function closeAllDropdowns() {
  document.querySelectorAll('.colab-dropdown.open').forEach(d => {
    d.classList.remove('open');
    d.querySelector('.colab-dropdown-menu').classList.add('colab-hidden');
    d.querySelector('.colab-dropdown-trigger').setAttribute('aria-expanded', 'false');
  });
}

function toggleDropdown(id) {
  const el = $(id);
  const wasOpen = el.classList.contains('open');
  closeAllDropdowns();
  if (wasOpen) return;
  el.classList.add('open');
  el.querySelector('.colab-dropdown-menu').classList.remove('colab-hidden');
  el.querySelector('.colab-dropdown-trigger').setAttribute('aria-expanded', 'true');
}

function renderDropdown(name, options, selectedId) {
  const input = $(name + 'Select');
  const active = options.find(o => o.id === (selectedId || input.value)) || options[0];
  input.value = active.id;
  $(name + 'TriggerLabel').textContent = active.label;
  const menu = $(name + 'Menu');
  menu.innerHTML = '';
  options.forEach(opt => {
    const sel = opt.id === active.id;
    const item = h('button', 'colab-dropdown-item' + (sel ? ' selected' : ''), opt.label);
    item.type = 'button';
    item.setAttribute('role', 'option');
    item.setAttribute('aria-selected', String(sel));
    item.onclick = () => { renderDropdown(name, options, opt.id); closeAllDropdowns(); };
    menu.appendChild(item);
  });
}

function populateGPUs(list) {
  const next = (list && list.length) ? list : DEFAULT_GPUS;
  const sig = JSON.stringify(next);
  if (sig === gpuOptionsSig) return; // rebuild the menu only when the catalog changes
  gpuOptionsSig = sig;
  renderDropdown('gpu', next);
}

document.addEventListener('click', (ev) => {
  if (!ev.target.closest('.colab-dropdown')) closeAllDropdowns();
  if (!ev.target.closest('#usageChartWrap')) $('usageTip').classList.remove('show');
});
document.addEventListener('keydown', (ev) => {
  if (ev.key !== 'Escape') return;
  closeAllDropdowns();
  closeModal('oauthModal');
  closeModal('keyModal');
});
window.addEventListener('storage', (ev) => {
  // Logged in to CPA in another tab: pick the new session up without a reload.
  if (ev.key === CPA_AUTH_STORAGE && getMgmtKey() && !lastState) refreshStatus(true);
  if (ev.key === 'cli-proxy-language' && detectLang() !== lang) {
    lang = detectLang();
    applyI18n();
    if (lastUsage) renderUsage(lastUsage);
  }
});

function applyI18n() {
  document.querySelectorAll('[data-i18n]').forEach(el => { el.textContent = t(el.dataset.i18n); });
  $('modelInput').placeholder = PLACEHOLDERS[currentRunner] || '';
  $('cmdInput').placeholder = PLACEHOLDERS.custom;
  if (lastState) return renderState(lastState);
  $('phaseBadge').textContent = t('phases').idle;
  $('btnCleanup').textContent = t('cleanup');
  $('btnStartModel').textContent = t('loadModel');
}

// CPA's own login. When "Remember password" is ticked at the CPA login page, the management
// center persists its session in localStorage['cli-proxy-auth'] (same origin as this panel),
// obfuscated as 'enc::v2::' + base64(utf8 XOR 'cli-proxy-api-webui::secure-storage|<host>');
// legacy 'enc::v1::' values also mix in navigator.userAgent. Reading it lets the panel reuse
// the CPA login on any browser instead of asking for the key a second time.
const CPA_AUTH_STORAGE = 'cli-proxy-auth';
const CPA_OBF_SEED = 'cli-proxy-api-webui::secure-storage';
const rejectedKeys = new Set();

function cpaDeobfuscate(raw) {
  const v1 = raw.indexOf('enc::v1::') === 0;
  if (!v1 && raw.indexOf('enc::v2::') !== 0) return raw;
  const seed = new TextEncoder().encode(CPA_OBF_SEED + '|' + window.location.host + (v1 ? '|' + navigator.userAgent : ''));
  const bin = atob(raw.slice(9));
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i) ^ seed[i % seed.length];
  return new TextDecoder().decode(out);
}

function getCPALoginKey() {
  try {
    const raw = localStorage.getItem(CPA_AUTH_STORAGE);
    if (!raw) return '';
    const parsed = JSON.parse(cpaDeobfuscate(raw));
    const st = parsed && parsed.state ? parsed.state : parsed;
    return st && typeof st.managementKey === 'string' ? st.managementKey.trim() : '';
  } catch (e) { return ''; }
}

function getSavedKey() {
  try {
    return localStorage.getItem(KEY_STORAGE) || sessionStorage.getItem('colab-gpu-cpa-mgmt-key')
      || localStorage.getItem('colab-gpu-cpa-mgmt-key') || '';
  } catch (e) { return ''; }
}

// The CPA login wins over a key typed into this panel earlier; a key the server rejected is
// skipped so a stale one never loops the key dialog.
function getMgmtKey() {
  return [getCPALoginKey(), getSavedKey()].find(k => k && !rejectedKeys.has(k)) || '';
}

function toast(msg, ms) {
  const el = $('toast');
  el.textContent = msg;
  el.classList.add('show');
  clearTimeout(el._t);
  el._t = setTimeout(() => el.classList.remove('show'), ms || 2600);
}

async function api(path, opts) {
  const key = getMgmtKey();
  if (!key) {
    openKeyModal();
    throw new Error(t('needKey'));
  }
  const res = await fetch('/v0/management/' + path, Object.assign({
    headers: { 'Authorization': 'Bearer ' + key, 'Content-Type': 'application/json' }
  }, opts || {}));
  const text = await res.text();
  let data = {};
  try { data = text ? JSON.parse(text) : {}; } catch (e) { data = { error: text }; }
  if (res.status === 401 || res.status === 403) {
    rejectedKeys.add(key);
    if (getMgmtKey()) return api(path, opts);
    openKeyModal();
    throw new Error('Unauthorized (' + res.status + ')');
  }
  if (!res.ok) throw new Error(data.error || ('HTTP ' + res.status));
  return data;
}

// post runs one panel action: disables its button while in flight and toasts any error.
async function post(btnId, path, body, done) {
  const btn = $(btnId);
  if (btn.disabled) return;
  btn.disabled = true;
  try {
    done(await api(path, { method: 'POST', body: JSON.stringify(body || {}) }));
  } catch (e) {
    const noCU = String(e.message).includes('no Colab Compute Units left');
    toast(noCU ? t('noComputeUnits') : e.message, noCU ? 6000 : undefined);
  } finally {
    btn.disabled = false;
  }
}

function setRunner(r) {
  currentRunner = r;
  document.querySelectorAll('.colab-runner-bar button').forEach(b => {
    b.classList.toggle('btn-primary', b.dataset.runner === r);
    b.classList.toggle('btn-secondary', b.dataset.runner !== r);
  });
  const isCustom = r === 'custom';
  show('stdFields', !isCustom);
  show('customFields', isCustom);
  show('extraArgsField', !isCustom && r !== 'ollama');
  $('modelInput').placeholder = PLACEHOLDERS[r] || '';
  const portEl = $('portInput');
  if (!portEl.value || portEl.value === '8000' || portEl.value === '11434') {
    portEl.value = r === 'ollama' ? '11434' : '8000';
  }
}

function openModal(id) { show(id, true); }
function closeModal(id) { show(id, false); }

function openKeyModal() {
  $('mgmtKeyInput').value = getSavedKey();
  openModal('keyModal');
  setTimeout(() => $('mgmtKeyInput').focus(), 40);
}

function saveMgmtKey() {
  const v = $('mgmtKeyInput').value.trim();
  try { localStorage.setItem(KEY_STORAGE, v); } catch (e) {}
  rejectedKeys.delete(v);
  closeModal('keyModal');
  refreshStatus(true);
}

function openOAuthModal() {
  show('btnDisconnect', lastState && lastState.authorized);
  openModal('oauthModal');
}

function copyText(text) {
  const fallback = () => {
    const ta = h('textarea');
    ta.value = text;
    ta.style.position = 'fixed';
    ta.style.opacity = '0';
    document.body.appendChild(ta);
    ta.select();
    try { document.execCommand('copy'); } catch (e) {}
    document.body.removeChild(ta);
  };
  if (navigator.clipboard && navigator.clipboard.writeText) return navigator.clipboard.writeText(text).catch(fallback);
  fallback();
  return Promise.resolve();
}

function startOAuth() {
  post('btnGenAuth', 'colab/oauth/start', null, res => {
    if (!res.url || !String(res.url).startsWith('https://')) throw new Error('Invalid OAuth URL');
    const a = h('a', '', res.url);
    a.href = res.url;
    a.target = '_blank';
    a.rel = 'noopener noreferrer';
    $('oauthLinkBox').replaceChildren(a);
    show('oauthLinkBox', true);
  });
}

function exchangeOAuth() {
  const code = $('oauthCodeInput').value.trim();
  if (!code) return;
  post('btnOauthSubmit', 'colab/oauth/exchange', { code }, () => {
    $('oauthCodeInput').value = '';
    show('oauthLinkBox', false);
    closeModal('oauthModal');
    toast(t('oauthReady'));
    refreshStatus(true);
  });
}

function disconnectOAuth() {
  post('btnDisconnect', 'colab/oauth/disconnect', null, () => {
    closeModal('oauthModal');
    toast(t('oauthDisconnected'));
    refreshStatus(true);
  });
}

function startVM() {
  // Left empty, the server applies the configured idle_shutdown_minutes.
  const idleRaw = $('idleInput').value;
  const payload = { gpu: $('gpuSelect').value || 'AUTO' };
  if (idleRaw !== '') payload.idle_minutes = Math.max(0, parseInt(idleRaw, 10) || 0);
  post('btnStartVm', 'colab/vm/start', payload, () => refreshStatus(false));
}

function stopVM() {
  const booting = lastState && (lastState.phase === 'assigning' || lastState.phase === 'connecting');
  post(booting ? 'btnCancelVm' : 'btnStopVm', 'colab/vm/stop', null, () => refreshStatus(true));
}

function startModel() {
  const isCustom = currentRunner === 'custom';
  const payload = {
    runner: currentRunner,
    model: $(isCustom ? 'customModelInput' : 'modelInput').value.trim(),
    command: isCustom ? $('cmdInput').value.trim() : '',
    port: parseInt($('portInput').value, 10) || (currentRunner === 'ollama' ? 11434 : 8000),
    modality: $('modalitySelect').value || 'chat',
    extra_args: (isCustom || currentRunner === 'ollama') ? '' : $('extraArgsInput').value.trim(),
    hf_token: $('hfTokenInput').value.trim()
  };
  if (!isCustom && !payload.model) return toast(t('needModel'));
  if (isCustom && !payload.command) return toast(t('needCmd'));
  post('btnStartModel', 'colab/model/start', payload, () => {
    $('hfTokenInput').value = '';
    refreshStatus(false);
  });
}

function stopModel() {
  const loading = lastState && lastState.phase === 'loading_model';
  post(loading ? 'btnCancelModel' : 'btnStopModel', 'colab/model/stop', null, () => refreshStatus(true));
}

function syncModels() {
  post('btnSyncModels', 'colab/sync-models', null, () => { toast(t('synced')); refreshStatus(false); });
}

function cleanupOrphans() {
  post('btnCleanup', 'colab/cleanup', null, res => { toast(t('cleaned')(res.cleaned || 0)); refreshStatus(true); });
}

function renderState(s) {
  lastState = s;
  const p = s.phase || 'idle';
  const vmBooting = p === 'assigning' || p === 'connecting';
  const vmStopping = p === 'stopping';
  const vmAlive = !!s.vm_running;
  const modelLoading = p === 'loading_model';
  const modelReady = p === 'ready';

  const badge = $('phaseBadge');
  const pendingRel = p === 'idle' && s.orphan_count > 0;
  badge.textContent = pendingRel ? t('pendingRelease')(s.orphan_count) : (t('phases')[p] || p);
  badge.className = 'status-badge ' + (modelReady ? 'success'
    : (p === 'online' || vmBooting || modelLoading || vmStopping || pendingRel) ? 'warning' : 'muted');

  // Notices are toasted only for new events in this session, never replayed on page refresh.
  const seq = s.notice_seq || 0;
  if (seenNoticeSeq === null) {
    seenNoticeSeq = seq;
  } else if (seq > seenNoticeSeq && s.notice) {
    seenNoticeSeq = seq;
    toast(s.notice, 5500);
  }

  const hasCU = s.ccu && typeof s.ccu.currentBalance === 'number';
  if (hasCU) {
    $('cuPill').textContent = s.ccu.currentBalance.toFixed(1) + ' CU'
      + (s.ccu.consumptionRateHourly > 0 ? (' · ' + s.ccu.consumptionRateHourly.toFixed(1) + '/h') : '');
  }
  show('cuPill', hasCU);
  $('btnOAuth').textContent = s.authorized ? t('oauthConnected') : t('oauthMissing');
  $('btnCleanup').textContent = s.orphan_count > 0 ? (t('cleanup') + ' · ' + t('pendingRelease')(s.orphan_count)) : t('cleanup');
  $('extPill').textContent = s.external_vms > 0 ? t('externalVms')(s.external_vms) : '';
  show('extPill', s.external_vms > 0);

  // The idle field follows the configured default until the user edits it.
  if (!idleTouched && typeof s.default_idle_minutes === 'number') $('idleInput').value = String(s.default_idle_minutes);

  // Usage history is refetched only when a new session was recorded.
  const uVer = typeof s.usage_version === 'number' ? s.usage_version : 0;
  if (uVer !== lastUsageVersion) {
    lastUsageVersion = uVer;
    fetchUsage();
  }
  if (s.gpus && s.gpus.length) populateGPUs(s.gpus);

  // Stage 1: GPU instance
  show('vmForm', !vmBooting && !vmAlive && !vmStopping);
  show('vmBootRow', vmBooting || vmStopping);
  show('vmActiveRow', vmAlive);
  show('btnCancelVm', vmBooting);
  show('btnStopVm', vmAlive);
  if (vmBooting || vmStopping) {
    $('vmBootText').textContent = vmStopping ? t('vmStopping') : (p === 'assigning' ? t('vmAssigning') : t('vmConnecting'));
    $('vmBootSub').textContent = s.gpu ? ('GPU: ' + s.gpu) : '';
  }
  if (vmAlive) {
    const hw = s.hardware;
    $('vmHwName').textContent = (hw && hw.device_name) || s.gpu || 'Colab VM';
    $('vmHwEndpoint').textContent = s.endpoint ? ('Endpoint: ' + s.endpoint) : '';
    const pills = $('vmHwPills');
    pills.innerHTML = '';
    if (s.gpu) addPill(pills, s.gpu, true);
    if (hw && hw.vram_total_mb > 0) {
      addPill(pills, (hw.vram_used_mb / 1024).toFixed(1) + ' / ' + (hw.vram_total_mb / 1024).toFixed(1) + ' GB VRAM', true);
      if (hw.temp_c > 0) addPill(pills, hw.temp_c + '°C · ' + hw.util_pct + '%', true);
    }
    if (s.idle_minutes > 0 && s.idle_remaining_sec > 0) addPill(pills, t('idleLeft')(Math.ceil(s.idle_remaining_sec / 60)), false);
  }

  // Stage 2: model service
  show('modelEmpty', !vmAlive);
  show('modelActiveArea', vmAlive);
  show('modelHeaderActions', modelReady);
  show('modelLoadingRow', modelLoading);
  show('modelForm', !modelLoading);
  if (modelLoading) {
    $('modelLoadingText').textContent = t('modelLoading');
    $('modelLoadingSub').textContent = [s.runner, s.model, s.port ? (':' + s.port) : ''].filter(Boolean).join(' · ');
  }
  const hasLive = modelReady && s.live_models && s.live_models.length;
  if (hasLive) {
    $('liveModelsList').replaceChildren(...s.live_models.map(m => {
      const cp = h('button', 'btn btn-secondary btn-sm', t('copyId'));
      cp.type = 'button';
      cp.onclick = () => copyText(m.id).then(() => toast(t('copied') + ': ' + m.id));
      const sub = [s.runner, s.port ? ('127.0.0.1:' + s.port) : '', m.type].filter(Boolean).join(' · ');
      const row = h('div', 'item-row'), meta = h('div', 'item-meta'), actions = h('div', 'item-actions');
      meta.append(h('div', 'item-title colab-mono', m.id), h('div', 'item-subtitle', sub));
      actions.appendChild(cp);
      row.append(meta, actions);
      return row;
    }));
  }
  show('liveModelsList', hasLive);
  $('btnStartModel').textContent = modelReady ? t('switchModel') : t('loadModel');

  // Logs keep the user's scroll position unless it was already near the bottom.
  const hasLogs = s.logs && s.logs.length;
  if (hasLogs) {
    const box = $('logBox');
    const atBottom = $('logsCard').classList.contains('colab-hidden') || (box.scrollHeight - box.scrollTop - box.clientHeight < 36);
    show('logsCard', true);
    box.textContent = s.logs.join('\n');
    if (atBottom) box.scrollTop = box.scrollHeight;
    if (vmBooting || modelLoading) $('logsCard').open = true;
  }
  show('logsCard', hasLogs);

  schedulePoll(vmBooting || modelLoading || vmStopping ? 2000 : ((vmAlive || s.orphan_count > 0) ? 10000 : 20000));
}

const ymd = d => d.getFullYear() + '-' + pad2(d.getMonth() + 1) + '-' + pad2(d.getDate());

function emptyUsageReport() {
  const daily = [];
  const now = new Date();
  for (let i = 52 * 7 + now.getDay(); i >= 0; i--) {
    daily.push({ date: ymd(new Date(now.getFullYear(), now.getMonth(), now.getDate() - i)), cu: 0, sessions: 0, duration_sec: 0 });
  }
  return { days: 365, today_cu: 0, range_cu: 0, total_cu: 0, session_count: 0, total_sessions: 0, daily: daily, sessions: [] };
}

function formatDuration(sec) {
  sec = Math.max(0, Math.floor(sec || 0));
  if (sec < 60) return sec + 's';
  const m = Math.floor(sec / 60);
  if (m < 60) return m + 'm';
  return Math.floor(m / 60) + 'h' + (m % 60 > 0 ? ' ' + (m % 60) + 'm' : '');
}

function parseTime(iso) {
  const d = iso ? new Date(iso) : null;
  return d && !isNaN(d.getTime()) ? d : null;
}

// YYYY-MM-DD as a local date (new Date('YYYY-MM-DD') would be UTC midnight).
function localDate(s) {
  const p = String(s || '').split('-');
  return new Date(parseInt(p[0], 10) || 2026, (parseInt(p[1], 10) || 1) - 1, parseInt(p[2], 10) || 1);
}

const cuText = (v, estimated) => (estimated ? '~' : '') + (v || 0).toFixed(2) + ' CU';

function formatClock(iso) {
  const d = parseTime(iso);
  return d ? pad2(d.getHours()) + ':' + pad2(d.getMinutes()) : '';
}

// The server sends one page of sessions: a single day (usageDate) or the 7 most recent days
// with sessions; older=true appends the next page before the oldest day already shown.
async function fetchUsage(older) {
  if (!getMgmtKey()) return renderUsage(emptyUsageReport());
  const prev = lastUsage;
  if (older && !(prev && prev.older)) return;
  const reqId = ++usageReqSeq;
  const q = usageDate ? '&date=' + usageDate : (older ? '&before=' + prev.older : '');
  $('btnUsageOlder').disabled = !!older;
  try {
    const rep = await api('colab/usage?days=365&tz=' + new Date().getTimezoneOffset() + q);
    if (reqId !== usageReqSeq) return;
    if (older && !usageDate) rep.sessions = prev.sessions.concat(rep.sessions || []);
    renderUsage(rep);
  } catch (e) {
    if (reqId !== usageReqSeq) return;
    if (older) toast(e.message);
    else if (!lastUsage) renderUsage(emptyUsageReport());
  } finally {
    $('btnUsageOlder').disabled = false;
  }
}

// Clicking a heatmap day narrows the list to it; clicking it again (or "Show all") goes back.
function selectUsageDate(date) {
  usageDate = usageDate === date ? '' : date;
  fetchUsage();
}

function renderUsage(rep) {
  const r = lastUsage = rep || emptyUsageReport();
  const pills = $('usagePills');
  pills.innerHTML = '';
  const totalCU = typeof r.total_cu === 'number' ? r.total_cu : (r.range_cu || 0);
  const totalRuns = typeof r.total_sessions === 'number' ? r.total_sessions : (r.session_count || 0);
  addPill(pills, t('usageToday')((r.today_cu || 0).toFixed(2)), true);
  addPill(pills, t('usageTotal')(totalCU.toFixed(2)), true);
  addPill(pills, t('usageRuns')(totalRuns), false);
  renderUsageHeatmap(r.daily || []);
  renderSessions(r.sessions || [], r.older);
}

// Sessions arrive newest first in whole days; each day gets a header with its CU total.
function renderSessions(sessions, older) {
  show('usageList', sessions.length || usageDate);
  show('btnUsageAll', usageDate);
  show('usageOlder', older && !usageDate);
  const reasons = t('stopReasons') || {}, days = new Map();
  sessions.forEach(s => {
    const d = parseTime(s.started_at), key = d ? ymd(d) : '';
    if (!days.has(key)) days.set(key, []);
    days.get(key).push(s);
  });
  const row = s => {
    const gpuLabel = s.device_name ? (s.device_name + (s.gpu && !s.device_name.includes(s.gpu) ? (' (' + s.gpu + ')') : '')) : (s.gpu || 'Colab VM');
    const modelLabel = (s.models && s.models.length) ? s.models.join(', ') : t('noModelLoaded');
    const el = h('div', 'colab-session'), title = h('span', 'colab-session-title', gpuLabel + ' · ' + modelLabel);
    title.title = title.textContent;
    el.append(
      h('span', '', formatClock(s.started_at) + (s.ended_at ? (' – ' + formatClock(s.ended_at)) : '')),
      title,
      h('span', '', [formatDuration(s.duration_sec), reasons[s.stop_reason] || s.stop_reason || ''].filter(Boolean).join(' · ')),
      h('span', 'colab-session-cu', cuText(s.cu_used, s.estimated)));
    return el;
  };
  $('usageSessions').replaceChildren(...[...days].flatMap(([key, list]) => {
    const head = h('div', 'colab-session-day');
    head.append(
      h('span', '', key ? t('dayLabel')(localDate(key)) : '—'),
      h('span', '', cuText(list.reduce((sum, s) => sum + (s.cu_used || 0), 0), list.some(s => s.estimated))));
    return [head, ...list.map(row)];
  }));
}

// Sunday-aligned weeks of fixed-size rounded blocks (react-activity-calendar / kibo-ui geometry),
// as many recent weeks as fit the card width instead of a year of tiny specks.
function renderUsageHeatmap(daily) {
  const svg = $('usageChart'), tip = $('usageTip'), wrap = $('usageChartWrap');
  svg.innerHTML = '';
  if (!daily || !daily.length) return;
  const el = (tag, attrs, text) => {
    const node = document.createElementNS('http://www.w3.org/2000/svg', tag);
    for (const k in attrs) node.setAttribute(k, String(attrs[k]));
    if (text !== undefined) node.textContent = text;
    return svg.appendChild(node);
  };

  const gap = 5, padL = 28, padT = 22;
  const availW = Math.max(300, (wrap.clientWidth || 800) - padL);
  const maxCols = Math.max(12, Math.min(36, Math.floor((availW + gap) / (18 + gap))));
  const allWeeks = [];
  let week = new Array(7).fill(null);
  daily.forEach((d, idx) => {
    const dow = localDate(d.date).getDay();
    if (dow === 0 && idx > 0) {
      allWeeks.push(week);
      week = new Array(7).fill(null);
    }
    week[dow] = d;
  });
  if (week.some(Boolean)) allWeeks.push(week);
  const weeks = allWeeks.slice(-maxCols);
  const cols = weeks.length;
  // Spread the leftover width so the grid's right edge lines up with the card header.
  const size = Math.max(16, Math.min(20, (availW - (cols - 1) * gap) / cols));
  const radius = Math.round(size * 0.24 * 10) / 10;
  const step = size + gap;
  const W = Math.round(padL + cols * step - gap);
  const H = Math.ceil(padT + 7 * step - gap + 2);
  svg.setAttribute('width', String(W));
  svg.setAttribute('height', String(H));
  svg.setAttribute('viewBox', '0 0 ' + W + ' ' + H);

  let maxCU = 0;
  weeks.forEach(w => w.forEach(d => { if (d && d.cu > maxCU) maxCU = d.cu; }));
  const levelFor = (v) => {
    if (!(v > 0)) return 0;
    const ratio = v / Math.max(maxCU, 0.5);
    return ratio <= 0.25 ? 1 : ratio <= 0.5 ? 2 : ratio <= 0.75 ? 3 : 4;
  };
  const label = { fill: 'var(--text-tertiary)', 'font-size': 11.5 };

  const dayLabels = t('hmDays') || {};
  [1, 3, 5].forEach(row => el('text', Object.assign({ x: padL - 8, y: padT + row * step + size / 2, 'text-anchor': 'end', 'dominant-baseline': 'central' }, label), dayLabels[row] || ''));

  // Month labels follow react-activity-calendar's getMonthLabels(): edge labels need 3 weeks of room.
  const months = t('hmMonths') || [];
  const raw = [];
  weeks.forEach((w, i) => {
    const first = w.find(Boolean);
    if (!first) return;
    const mIdx = localDate(first.date).getMonth();
    const text = months[mIdx] || String(mIdx + 1);
    if (i === 0 || !raw.length || raw[raw.length - 1].text !== text) raw.push({ i, text });
  });
  raw.filter((m, idx, arr) => idx === 0 ? (arr.length === 1 || arr[1].i - m.i >= 3)
    : idx === arr.length - 1 ? cols - m.i >= 3 : true)
    .forEach(m => el('text', Object.assign({ x: padL + m.i * step, y: 2, 'dominant-baseline': 'hanging' }, label), m.text));

  weeks.forEach((w, col) => w.forEach((d, row) => {
    if (!d) return;
    const val = d.cu || 0;
    const sq = el('rect', {
      x: padL + col * step, y: padT + row * step, width: size, height: size, rx: radius, ry: radius,
      fill: 'var(--colab-hm-' + levelFor(val) + ')', stroke: 'var(--colab-hm-border)', 'stroke-width': 1,
      class: 'colab-hm-cell' + (d.sessions > 0 ? ' has-data' : '') + (d.date === usageDate ? ' selected' : '')
    });
    const showTip = () => {
      const sr = sq.getBoundingClientRect(), wr = wrap.getBoundingClientRect();
      tip.textContent = d.date + ' · ' + val.toFixed(2) + ' CU'
        + (d.sessions > 0 ? (' · ' + d.sessions + 'x · ' + formatDuration(d.duration_sec)) : '');
      const half = Math.ceil((tip.offsetWidth || 160) / 2) + 10;
      tip.style.left = Math.max(half, Math.min(wrap.clientWidth - half, sr.left - wr.left + sr.width / 2)) + 'px';
      tip.style.top = Math.max(28, sr.top - wr.top) + 'px';
      tip.classList.add('show');
    };
    sq.addEventListener('mouseenter', showTip);
    sq.addEventListener('mouseleave', () => tip.classList.remove('show'));
    sq.addEventListener('click', () => {
      showTip();
      if (d.sessions > 0) selectUsageDate(d.date);
    });
  }));
}

(function bindHeatmapResize() {
  const wrap = $('usageChartWrap');
  let lastW = 0;
  const onResize = () => {
    const w = Math.round(wrap.clientWidth || 0);
    if (w > 0 && Math.abs(w - lastW) >= 16) {
      lastW = w;
      if (lastUsage && lastUsage.daily) renderUsageHeatmap(lastUsage.daily);
    }
  };
  if (typeof ResizeObserver !== 'undefined') new ResizeObserver(onResize).observe(wrap);
  else window.addEventListener('resize', onResize);
})();

function schedulePoll(ms) {
  clearTimeout(pollTimer);
  pollTimer = setTimeout(() => refreshStatus(false), ms);
}

async function refreshStatus(force) {
  if (!getMgmtKey()) return schedulePoll(15000);
  const reqId = ++statusReqSeq;
  try {
    const s = await api('colab/status' + (force ? '?refresh=1' : ''));
    if (reqId !== statusReqSeq) return;
    renderState(s);
    if (force) fetchUsage();
  } catch (e) {
    if (reqId === statusReqSeq) schedulePoll(12000);
  }
}

document.addEventListener('visibilitychange', () => {
  if (!document.hidden && getMgmtKey()) refreshStatus(true);
});
[['mgmtKeyInput', saveMgmtKey], ['oauthCodeInput', exchangeOAuth], ['idleInput', startVM], ['modelInput', startModel],
 ['cmdInput', startModel], ['customModelInput', startModel], ['extraArgsInput', startModel]].forEach(([id, fn]) => {
  $(id).addEventListener('keydown', (ev) => { if (ev.key === 'Enter') { ev.preventDefault(); fn(); } });
});
$('idleInput').addEventListener('input', () => { idleTouched = true; });

populateGPUs(DEFAULT_GPUS);
renderDropdown('modality', MODALITY_OPTIONS, 'chat');
applyI18n();
setRunner('vllm');
renderUsage(emptyUsageReport());
if (getMgmtKey()) refreshStatus(true);
</script>
</body>
</html>`
