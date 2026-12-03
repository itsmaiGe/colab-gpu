package main

const panelHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Colab GPU</title>
<!-- Standalone fallback stylesheet (automatically removed once CPA host stylesheet is adopted) -->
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
<!-- Live CPA host stylesheet & theme adoption (runs before first paint) -->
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
      // Dynamically measure CPA floating top header so future CPA versions never overlap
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
<!-- Minimal plugin-scoped layout glue (all base components come directly from CPA's stylesheet) -->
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
/* CPA-style button + floating menu dropdown (avoids Chromium native select double/edge arrows) */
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
.colab-details { display: block; margin-top: 6px; border-top: 1px solid var(--border-color); padding-top: 12px; }
.colab-details > summary { cursor: pointer; user-select: none; font-size: 13px; font-weight: 600; color: var(--text-secondary); list-style: none; display: inline-flex; align-items: center; gap: 6px; }
.colab-details > summary::-webkit-details-marker { display: none; }
.colab-details > summary::before { content: "▸"; font-size: 11px; transition: transform .15s; display: inline-block; }
.colab-details[open] > summary::before { transform: rotate(90deg); }
.colab-details > summary:hover { color: var(--text-primary); }
.colab-adv-body { margin-top: 14px; }
.colab-foot { margin-top: 16px; padding-top: 14px; border-top: 1px solid var(--border-color); display: flex; justify-content: flex-end; align-items: center; gap: 10px; }
.colab-pills { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 4px; }
.colab-log { margin: 12px 0 0; padding: 12px; border-radius: 8px; background: var(--bg-secondary); border: 1px solid var(--border-color); font-size: 12px; line-height: 1.55; max-height: 240px; overflow-y: auto; white-space: pre-wrap; word-break: break-word; color: var(--text-secondary); }
.colab-link { margin: 10px 0; padding: 10px 12px; border-radius: 8px; background: var(--bg-secondary); border: 1px solid var(--border-color); font-size: 12px; word-break: break-all; }
.colab-link a { color: var(--primary-color); text-decoration: none; }
.colab-link a:hover { text-decoration: underline; }
.colab-toast { position: fixed; bottom: 22px; right: 22px; max-width: min(460px, calc(100vw - 44px)); padding: 10px 14px; border-radius: 8px; background: var(--text-primary); color: var(--bg-primary); font-size: 13px; font-weight: 500; line-height: 1.45; word-break: break-word; opacity: 0; transform: translateY(6px); pointer-events: none; transition: opacity .18s, transform .18s; z-index: 2500; }
.colab-toast.show { opacity: 1; transform: translateY(0); }
/* Responsive fixed-pixel Compute Units activity heatmap (react-activity-calendar / kibo-ui geometry) */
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
.colab-hm-cell { cursor: pointer; transition: filter .12s, stroke .12s; }
.colab-hm-cell:hover { stroke: var(--text-primary) !important; stroke-width: 1.5 !important; filter: brightness(1.06); }
.colab-chart-tip { position: absolute; pointer-events: none; padding: 6px 10px; border-radius: 8px; background: var(--text-primary); color: var(--bg-primary); font-size: 12px; font-weight: 500; white-space: nowrap; transform: translate(-50%, -100%); margin-top: -10px; opacity: 0; transition: opacity .12s; z-index: 20; box-shadow: 0 6px 18px rgba(0, 0, 0, 0.22); }
.colab-chart-tip.show { opacity: 1; }
.colab-session-list { margin-top: 12px; max-height: 360px; overflow-y: auto; }
/* Flat-printed 2D GPU holographic collector card (solid matte cardstock + pokemon-cards-css foil + damped spring) */
.colab-jackpot-overlay {
  --sp-1: hsl(2, 100%, 73%);
  --sp-2: hsl(53, 100%, 69%);
  --sp-3: hsl(93, 100%, 69%);
  --sp-4: hsl(176, 100%, 76%);
  --sp-5: hsl(228, 100%, 74%);
  --sp-6: hsl(283, 100%, 73%);
  position: fixed; inset: 0; z-index: 3000;
  display: flex; align-items: center; justify-content: center; padding: 24px;
  background: rgba(8, 10, 15, 0.78);
  backdrop-filter: blur(10px); -webkit-backdrop-filter: blur(10px);
  opacity: 0; pointer-events: none; perspective: 1200px;
}
.colab-jackpot-overlay.active { pointer-events: auto; }
.colab-holo-stage {
  transform-style: preserve-3d;
  will-change: transform, opacity;
}
.colab-holo-card {
  --rx: 0deg; --ry: 0deg;
  --px: 50%; --py: 50%;
  --bgx: 50%; --bgy: 50%;
  --ang: 125deg;
  --from-center: 0; --o: 0;
  --shx: 0px; --shy: 28px;
  position: relative;
  width: min(310px, 82vw);
  aspect-ratio: 0.718;
  border-radius: 4.55% / 3.5%;
  padding: 1.5px;
  /* Rotating prismatic champagne-titanium rim along the 1.5px card bevel */
  background: conic-gradient(
    from var(--ang) at var(--px) var(--py),
    rgba(218, 193, 140, 0.24) 0deg,
    rgba(130, 224, 255, 0.76) 55deg,
    rgba(255, 226, 150, 0.92) 115deg,
    rgba(255, 142, 214, 0.72) 170deg,
    rgba(218, 193, 140, 0.24) 225deg,
    rgba(155, 206, 255, 0.56) 295deg,
    rgba(218, 193, 140, 0.24) 360deg
  );
  transform: rotateY(var(--ry)) rotateX(var(--rx));
  transform-style: preserve-3d;
  will-change: transform, box-shadow;
  box-shadow:
    var(--shx) var(--shy) 56px -10px rgba(0, 0, 0, 0.84),
    0 0 38px -14px rgba(226, 198, 138, calc(var(--o) * 0.36));
  cursor: pointer;
  touch-action: none;
  user-select: none;
}
.colab-holo-inner {
  position: relative; width: 100%; height: 100%;
  border-radius: calc(4.55% - 1px) / calc(3.5% - 1px);
  overflow: hidden;
  /* Pure flat solid matte obsidian cardstock — zero background gradient */
  background: #111318;
  display: grid; grid-template-rows: auto 1fr auto;
  padding: 20px 20px 22px;
  isolation: isolate;
}
/* Printed flat metallic-gold inner collector frame */
.colab-holo-inner::after {
  content: ""; position: absolute; inset: 10px; border-radius: 3.2% / 2.3%;
  border: 1px solid rgba(216, 191, 138, 0.24);
  pointer-events: none; z-index: 5;
}
/* Layer 1 (laminated over entire flat printed card): Sunpillar + 133deg optical diffraction grating */
.colab-holo-shine,
.colab-holo-shine::before,
.colab-holo-shine::after {
  position: absolute; inset: 0; border-radius: inherit; pointer-events: none;
}
.colab-holo-shine {
  z-index: 3;
  background-image:
    repeating-linear-gradient(0deg,
      var(--sp-1) 5%, var(--sp-2) 10%, var(--sp-3) 15%,
      var(--sp-4) 20%, var(--sp-5) 25%, var(--sp-6) 30%, var(--sp-1) 35%),
    repeating-linear-gradient(133deg,
      #101522 0%, hsl(42, 26%, 64%) 3.6%, hsl(192, 54%, 80%) 4.5%,
      hsl(42, 26%, 64%) 5.4%, #101522 10%, #101522 12%),
    radial-gradient(farthest-corner circle at var(--px) var(--py),
      hsla(0, 0%, 100%, 0.14) 8%, hsla(0, 0%, 0%, 0.16) 34%, hsla(0, 0%, 0%, 0.68) 110%);
  background-position:
    0% var(--bgy),
    calc(var(--bgx) + (var(--bgy) * 0.25)) var(--bgy),
    var(--bgx) var(--bgy);
  background-size: 200% 650%, 280% 100%, 200% 100%;
  background-blend-mode: hue, hard-light, normal;
  mix-blend-mode: color-dodge;
  filter: brightness(calc((var(--from-center) * 0.28) + 0.62)) contrast(1.8) saturate(1.55);
  opacity: calc(var(--o) * 0.78);
}
/* Layer 2: Counter-parallax subtle cross-hatched diamond holographic lamination */
.colab-holo-shine::after {
  content: "";
  background-image:
    repeating-linear-gradient(55deg,
      hsl(38, 92%, 78%) 0%, hsl(204, 92%, 78%) 20%, hsl(48, 95%, 78%) 40%,
      hsl(168, 86%, 76%) 60%, hsl(292, 82%, 78%) 80%, hsl(38, 92%, 78%) 100%),
    repeating-linear-gradient(45deg,
      rgba(255,255,255,0.13) 0 1px, transparent 1px 4.5px),
    repeating-linear-gradient(-45deg,
      rgba(255,255,255,0.10) 0 1px, transparent 1px 4.5px);
  background-position:
    calc(((var(--bgx) - 50%) * -2.2) + 50%) calc(((var(--bgy) - 50%) * -2.2) + 50%),
    center, center;
  background-size: 320% 320%, 100% 100%, 100% 100%;
  background-blend-mode: hard-light, normal, normal;
  mix-blend-mode: exclusion;
  filter: brightness(calc((var(--from-center) * 0.26) + 0.56)) contrast(1.45) saturate(1.2);
  opacity: 0.34;
}
/* Layer 3: Micro-sparkle foil dust strictly inside the moving light cone */
.colab-holo-shine::before {
  content: "";
  background-image:
    radial-gradient(circle at 22% 28%, rgba(255,248,225,0.95) 0 0.85px, transparent 1.25px),
    radial-gradient(circle at 74% 19%, rgba(215,244,255,0.85) 0 0.75px, transparent 1.15px),
    radial-gradient(circle at 61% 66%, rgba(255,244,218,0.9) 0 0.85px, transparent 1.25px),
    radial-gradient(circle at 31% 78%, rgba(255,230,248,0.8) 0 0.75px, transparent 1.15px),
    radial-gradient(circle at 86% 52%, rgba(255,250,235,0.9) 0 0.7px, transparent 1.15px);
  background-size: 46px 46px, 58px 58px, 52px 52px, 64px 64px, 42px 42px;
  background-position:
    calc(var(--bgx) * 0.4) calc(var(--bgy) * 0.4),
    calc(var(--bgx) * -0.3) calc(var(--bgy) * 0.35),
    calc(var(--bgx) * 0.25) calc(var(--bgy) * -0.25),
    center, center;
  -webkit-mask-image: radial-gradient(circle 145px at var(--px) var(--py), #000 0%, rgba(0,0,0,0.45) 48%, transparent 100%);
  mask-image: radial-gradient(circle 145px at var(--px) var(--py), #000 0%, rgba(0,0,0,0.45) 48%, transparent 100%);
  mix-blend-mode: screen;
  opacity: calc(var(--o) * 0.82);
}
/* Layer 4: Crisp glass/foil surface specular glare */
.colab-holo-glare {
  position: absolute; inset: 0; border-radius: inherit; pointer-events: none; z-index: 4;
  background-image:
    radial-gradient(farthest-corner circle at var(--px) var(--py),
      hsla(42, 60%, 96%, 0.42) 0%,
      hsla(205, 50%, 92%, 0.14) 24%,
      hsla(220, 20%, 8%, 0.34) 115%);
  mix-blend-mode: overlay;
  opacity: calc(var(--o) * 0.88);
}
/* Card face: flat printed collector layout with harmonized holographic champagne-gold foil typography */
.colab-holo-foil-text {
  background-image: linear-gradient(
    118deg,
    #b69658 0%,
    #f6e5bc 24%,
    #cdeaff 44%,
    #edd092 64%,
    #ebbce6 82%,
    #b69658 100%
  );
  background-size: 240% 240%;
  background-position: var(--px) var(--py);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}
.colab-holo-top {
  position: relative; z-index: 2;
  display: flex; align-items: center; justify-content: space-between;
  padding: 2px 4px 0;
}
.colab-holo-mark { width: 20px; height: 20px; opacity: 0.92; }
.colab-holo-vram {
  font-size: 10.5px; font-weight: 700; letter-spacing: 0.14em;
  text-transform: uppercase;
}
/* Flat 2D GPU illustration printed directly onto the card plane (zero drop-shadow, zero floating parallax) */
.colab-holo-art {
  position: relative; z-index: 2;
  display: flex; align-items: center; justify-content: center;
  min-height: 238px;
  padding: 4px 2px;
}
.colab-holo-gpu-svg {
  display: block;
  width: 234px;
  height: 238px;
  pointer-events: none;
  user-select: none;
}
.colab-holo-foot {
  position: relative; z-index: 2;
  display: flex; flex-direction: column; align-items: flex-start; gap: 3px;
  padding: 12px 4px 0;
  border-top: 1px solid rgba(216, 191, 138, 0.22);
}
.colab-holo-gpu {
  font-size: 46px; font-weight: 800; letter-spacing: -0.04em; line-height: 0.98;
}
.colab-holo-spec {
  font-size: 11px; font-weight: 600; letter-spacing: 0.08em;
  text-transform: uppercase;
  opacity: 0.88;
}
.colab-hidden { display: none !important; }
</style>
</head>
<body>
<main class="main-content colab-shell">
  <div class="stack">
    <!-- Native CPA Left-Aligned Page Header -->
    <header class="colab-header">
      <div class="colab-title-row">
        <h1>Colab GPU</h1>
        <span id="phaseBadge" class="status-badge muted">--</span>
        <span id="cuPill" class="pill colab-mono colab-hidden"></span>
        <span id="extPill" class="pill colab-hidden"></span>
      </div>
      <div class="colab-toolbar">
        <button type="button" id="btnOAuth" class="btn btn-secondary btn-sm" onclick="openOAuthModal()">OAuth</button>
        <button type="button" id="btnKey" class="btn btn-secondary btn-sm" onclick="openKeyModal()"></button>
        <button type="button" id="btnCleanup" class="btn btn-ghost btn-sm" onclick="cleanupOrphans()"></button>
        <button type="button" id="btnPreviewCard" class="btn btn-ghost btn-sm" onclick="previewTopTierCard()" aria-label="Preview Top GPU Card">✦</button>
      </div>
    </header>

    <!-- Stage 1: GPU Instance Card -->
    <section class="card">
      <div class="card-header">
        <span id="lblVmCard" class="title"></span>
        <div class="item-actions">
          <button type="button" id="btnCancelVm" class="btn btn-danger btn-sm colab-hidden" onclick="stopVM()"></button>
          <button type="button" id="btnStopVm" class="btn btn-danger btn-sm colab-hidden" onclick="stopVM()"></button>
        </div>
      </div>

      <!-- VM Stopped Form: pick GPU + idle shutdown and boot immediately (no model required!) -->
      <div id="vmForm">
        <div class="colab-grid">
          <div class="form-group" style="margin-bottom:0">
            <label id="lblGpu"></label>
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
            <label id="lblIdleMin" for="idleInput"></label>
            <input id="idleInput" class="input colab-input colab-mono" type="number" min="0" max="720" value="">
          </div>
        </div>
        <div class="colab-foot">
          <button type="button" id="btnStartVm" class="btn btn-primary" onclick="startVM()"></button>
        </div>
      </div>

      <!-- VM Booting Row -->
      <div id="vmBootRow" class="item-row colab-hidden">
        <div class="item-meta">
          <div class="item-title" style="display:flex;align-items:center;gap:8px">
            <span class="loading-spinner" aria-hidden="true"></span>
            <span id="vmBootText"></span>
          </div>
          <div id="vmBootSub" class="item-subtitle"></div>
        </div>
      </div>

      <!-- VM Active Hardware Row -->
      <div id="vmActiveRow" class="item-row colab-hidden">
        <div class="item-meta">
          <div id="vmHwName" class="item-title">--</div>
          <div id="vmHwEndpoint" class="item-subtitle"></div>
          <div id="vmHwPills" class="colab-pills"></div>
        </div>
      </div>
    </section>

    <!-- Stage 2: Model Serving Card (load / hot-switch / unload on the live GPU VM) -->
    <section class="card">
      <div class="card-header">
        <span id="lblModelCard" class="title"></span>
        <div id="modelHeaderActions" class="item-actions colab-hidden">
          <button type="button" id="btnSyncModels" class="btn btn-secondary btn-sm" onclick="syncModels()"></button>
          <button type="button" id="btnStopModel" class="btn btn-danger btn-sm" onclick="stopModel()"></button>
        </div>
      </div>

      <!-- Shown while VM is not yet online -->
      <div id="modelEmpty" class="empty-state">
        <div class="empty-content">
          <div>
            <div id="lblModelEmptyTitle" class="empty-title"></div>
            <div id="lblModelEmptyDesc" class="empty-desc"></div>
          </div>
        </div>
      </div>

      <!-- Shown while VM is online (online / loading_model / ready) -->
      <div id="modelActiveArea" class="colab-hidden">
        <!-- Live Registered Models (shown when phase == ready) -->
        <div id="liveModelsList" class="item-list colab-hidden" style="margin-bottom:16px"></div>

        <!-- Model Loading Status (shown when phase == loading_model) -->
        <div id="modelLoadingRow" class="item-row colab-hidden" style="margin-bottom:16px">
          <div class="item-meta">
            <div class="item-title" style="display:flex;align-items:center;gap:8px">
              <span class="loading-spinner" aria-hidden="true"></span>
              <span id="modelLoadingText"></span>
            </div>
            <div id="modelLoadingSub" class="item-subtitle"></div>
          </div>
          <div class="item-actions">
            <button type="button" id="btnCancelModel" class="btn btn-danger btn-sm" onclick="stopModel()"></button>
          </div>
        </div>

        <!-- Model Launch / Hot-Switch Form -->
        <div id="modelForm">
          <div class="form-group">
            <label id="lblRunner"></label>
            <div class="colab-runner-bar" role="tablist">
              <button type="button" data-runner="vllm" class="btn btn-sm btn-primary" onclick="setRunner('vllm')">vLLM</button>
              <button type="button" data-runner="sglang" class="btn btn-sm btn-secondary" onclick="setRunner('sglang')">SGLang</button>
              <button type="button" data-runner="ollama" class="btn btn-sm btn-secondary" onclick="setRunner('ollama')">Ollama</button>
              <button type="button" data-runner="custom" class="btn btn-sm btn-secondary" onclick="setRunner('custom')">Custom</button>
            </div>
          </div>

          <div id="stdFields" class="form-group">
            <label id="lblModel" for="modelInput"></label>
            <input id="modelInput" class="input colab-input colab-mono" type="text" autocomplete="off">
          </div>

          <div id="customFields" class="colab-hidden">
            <div class="form-group">
              <label id="lblCommand" for="cmdInput"></label>
              <input id="cmdInput" class="input colab-input colab-mono" type="text" autocomplete="off">
            </div>
            <div class="form-group">
              <label id="lblCustomModel" for="customModelInput"></label>
              <input id="customModelInput" class="input colab-input colab-mono" type="text" autocomplete="off">
            </div>
          </div>

          <details id="advDetails" class="colab-details">
            <summary id="advSummary"></summary>
            <div class="colab-adv-body colab-grid">
              <div class="form-group" style="margin-bottom:0">
                <label id="lblPort" for="portInput"></label>
                <input id="portInput" class="input colab-input colab-mono" type="number" min="1" max="65535" value="8000">
              </div>
              <div class="form-group" style="margin-bottom:0">
                <label id="lblModality"></label>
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
                <label id="lblExtraArgs" for="extraArgsInput"></label>
                <input id="extraArgsInput" class="input colab-input colab-mono" type="text" autocomplete="off" placeholder="--max-model-len 65536">
              </div>
              <div class="form-group" style="margin-bottom:0">
                <label id="lblHfToken" for="hfTokenInput"></label>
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

    <!-- Compute Units Usage Analytics & Collapsible Session History Card -->
    <section id="usageCard" class="card">
      <div class="card-header">
        <span id="lblUsageCard" class="title"></span>
        <div id="usagePills" class="colab-pills" style="margin-top:0"></div>
      </div>
      <div id="usageChartWrap" class="colab-chart-wrap">
        <svg id="usageChart" class="colab-chart-svg" role="img" aria-label="Daily Compute Units Activity"></svg>
        <div id="usageTip" class="colab-chart-tip colab-mono"></div>
      </div>
      <details id="usageDetails" class="colab-details colab-hidden">
        <summary><span id="lblUsageDetails"></span> <span id="usageDetailsCount" class="pill colab-mono">0</span></summary>
        <div id="usageSessions" class="item-list colab-session-list"></div>
      </details>
    </section>

    <!-- Logs Card (hidden when empty) -->
    <section id="logsCard" class="card colab-hidden">
      <details id="logsDetails" class="colab-details" style="border-top:0;padding-top:0;margin-top:0">
        <summary><span id="lblLogs"></span> <span id="logsCount" class="pill colab-mono">0</span></summary>
        <pre id="logBox" class="colab-log colab-mono"></pre>
      </details>
    </section>
  </div>
</main>

<!-- Native CPA Modals (explicit 520px width matching CPA's <Modal width={520}>) -->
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
        <button type="button" id="btnGenAuth" class="btn btn-primary btn-sm" style="flex:1" onclick="startOAuth()"></button>
        <button type="button" id="btnDisconnect" class="btn btn-ghost btn-sm colab-hidden" style="color:var(--danger-color)" onclick="disconnectOAuth()"></button>
      </div>
      <div id="oauthLinkBox" class="colab-link colab-mono colab-hidden"></div>
      <div class="form-group" style="margin-bottom:0">
        <label id="lblOauthCode" for="oauthCodeInput"></label>
        <input id="oauthCodeInput" class="input colab-input colab-mono" type="text" autocomplete="off" placeholder="4/0A...">
      </div>
    </div>
    <div class="modal-footer">
      <button type="button" class="btn btn-secondary btn-sm" onclick="closeModal('oauthModal')" id="btnOauthCancel"></button>
      <button type="button" class="btn btn-primary btn-sm" onclick="exchangeOAuth()" id="btnOauthSubmit"></button>
    </div>
  </div>
</div>

<div id="keyModal" class="modal-overlay colab-hidden" onclick="if(event.target===this)closeModal('keyModal')">
  <div class="modal colab-modal" role="dialog" aria-modal="true">
    <button type="button" class="modal-close-floating" onclick="closeModal('keyModal')" aria-label="Close">
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>
    </button>
    <div class="modal-header">
      <h2 id="mKeyTitle" class="modal-title"></h2>
    </div>
    <div class="modal-body">
      <div class="form-group" style="margin-bottom:0">
        <label id="lblMgmtKey" for="mgmtKeyInput"></label>
        <input id="mgmtKeyInput" class="input colab-input colab-mono" type="password" autocomplete="off">
      </div>
    </div>
    <div class="modal-footer">
      <button type="button" class="btn btn-secondary btn-sm" onclick="closeModal('keyModal')" id="btnKeyCancel"></button>
      <button type="button" class="btn btn-primary btn-sm" onclick="saveMgmtKey()" id="btnKeySave"></button>
    </div>
  </div>
</div>

<div id="toast" class="colab-toast"></div>

<!-- Top-tier GPU (G4 / A100 / H100) Flat-Printed 2D Holographic Collector Card -->
<div id="jackpotOverlay" class="colab-jackpot-overlay colab-hidden" role="dialog" aria-modal="true" onclick="closeJackpotCard()">
  <div id="jackpotStage" class="colab-holo-stage" onclick="event.stopPropagation()">
    <div id="jackpotCard" class="colab-holo-card">
      <div class="colab-holo-inner">
        <div class="colab-holo-top">
          <svg class="colab-holo-mark" viewBox="0 0 24 24" aria-hidden="true">
            <path fill="#b99a5c" d="M4.54 9.46L2.19 7.1a6.93 6.93 0 0 0 0 9.79l2.36-2.36a3.59 3.59 0 0 1-.01-5.07z"/>
            <path fill="#e3cb97" d="M2.19 7.1L4.54 9.46a3.59 3.59 0 0 1 5.08 0l1.71-2.93h-.01l-.01-.01a6.93 6.93 0 0 0-9.12.58z"/>
            <path fill="#e3cb97" d="M11.34 17.46a6.93 6.93 0 0 1-9.15-.57l2.36-2.36a3.59 3.59 0 0 0 5.08 0l1.71 2.93z"/>
            <path fill="#b99a5c" d="M12 7.1a6.93 6.93 0 0 0 0 9.79l2.36-2.36a3.59 3.59 0 1 1 5.08-5.08L21.8 7.1A6.93 6.93 0 0 0 12 7.1z"/>
            <path fill="#e3cb97" d="M21.81 7.1l-2.36 2.36a3.59 3.59 0 0 1-5.08 5.08L12 16.9a6.93 6.93 0 0 0 9.81-9.8z"/>
            <path fill="#b99a5c" d="M12.66 6.53l-1.33 2.27a3.6 3.6 0 0 1 1.32 1.33l1.34-2.27a6.9 6.9 0 0 0-1.33-1.33z"/>
            <path fill="#b99a5c" d="M12.66 17.47a6.9 6.9 0 0 1-1.33-1.33l1.33-2.27a3.6 3.6 0 0 0 1.33 1.33l-1.33 2.27z"/>
          </svg>
          <span id="jackpotVram" class="colab-holo-vram colab-holo-foil-text colab-mono">96 GB VRAM</span>
        </div>
        <div class="colab-holo-art" aria-hidden="true">
          <!-- Unified 2D flat editorial illustration in exact NVIDIA A100/H100/PRO 6000 3/4 pose -->
          <svg class="colab-holo-gpu-svg" viewBox="0 0 540 550" fill="none">
            <!-- PCIe dual-slot I/O bracket & mounting tongue -->
            <path d="M28,346 L32,494 L54,512 L54,500 L68,511 L68,523 L82,538 L92,522 L92,500 L92,360 Z" fill="#181b22" stroke="#c8ae79" stroke-width="2.2" stroke-linejoin="round"/>
            <!-- Exhaust vent bay + horizontal heatsink louver slats -->
            <polygon points="43,366 81,394 81,474 43,446" fill="#0d0f14" stroke="#8f7a52" stroke-width="1.4" stroke-linejoin="round"/>
            <path d="M45,376.4L79,402.4 M45,384.9L79,410.9 M45,393.3L79,419.3 M45,401.8L79,427.8 M45,410.2L79,436.2 M45,418.7L79,444.7 M45,427.1L79,453.1 M45,435.6L79,461.6" stroke="#4f5666" stroke-width="2.2" stroke-linecap="round"/>
            <!-- Lower metallic bracket retainer plate + hex screws -->
            <polygon points="41,452 83,483 83,493 41,462" fill="#c9b07c" stroke="#181b22" stroke-width="1.2" stroke-linejoin="round"/>
            <circle cx="48" cy="462" r="2.2" fill="#181b22"/>
            <circle cx="76" cy="483" r="2.2" fill="#181b22"/>
            <!-- Upper horizontal PCIe flange with screw notch -->
            <path d="M28,305 L25,319 L4,324 L4,334 L25,351 L34,348 L46,358 L76,380 L92,368 L92,358 L52,324 Z" fill="#1d2029" stroke="#d5bc89" stroke-width="2.2" stroke-linejoin="round"/>
            <circle cx="52" cy="347" r="3.4" fill="#111318" stroke="#9e875c" stroke-width="1.4"/>
            <!-- Main matte champagne-gold flat side shroud (exact A100 contour with PCIe retention notch) -->
            <path d="M92,358 L526,56 L502,200 L354,306 L344,304 L324,318 L324,327 L92,502 Z" fill="#9e824d" stroke="#dfca9b" stroke-width="2.4" stroke-linejoin="round"/>
            <!-- Pure 2D two-tone cel graphic cut across the shroud face (no blurry 3D shading) -->
            <path d="M92,358 L526,56 L508,162 L92,452 Z" fill="#b79b65"/>
            <path d="M350,178 L526,56 L502,200 L446,240 Z" fill="#cbb27e" opacity="0.52"/>
            <path d="M92,358 L526,56 L502,200 L354,306 L344,304 L324,318 L324,327 L92,502 Z" fill="none" stroke="#e5d1a3" stroke-width="2.2" stroke-linejoin="round"/>
            <!-- Iconic champagne-gold vertical fluted heatsink ridge -->
            <polygon points="52,324 494,24 526,56 92,358" fill="#181b23" stroke="#ebd7aa" stroke-width="2.2" stroke-linejoin="round"/>
            <path d="M64.3,315.7L104.1,349.6 M76.6,307.3L116.1,341.2 M88.8,299.0L128.2,332.8 M101.1,290.7L140.2,324.4 M113.4,282.3L152.3,316.1 M125.7,274.0L164.3,307.7 M137.9,265.7L176.4,299.3 M150.2,257.3L188.4,290.9 M162.5,249.0L200.5,282.5 M174.8,240.7L212.6,274.1 M187.1,232.3L224.6,265.7 M199.3,224.0L236.7,257.3 M211.6,215.7L248.7,248.9 M223.9,207.3L260.8,240.6 M236.2,199.0L272.8,232.2 M248.4,190.7L284.9,223.8 M260.7,182.3L296.9,215.4 M273.0,174.0L309.0,207.0 M285.3,165.7L321.1,198.6 M297.6,157.3L333.1,190.2 M309.8,149.0L345.2,181.8 M322.1,140.7L357.2,173.4 M334.4,132.3L369.3,165.1 M346.7,124.0L381.3,156.7 M358.9,115.7L393.4,148.3 M371.2,107.3L405.4,139.9 M383.5,99.0L417.5,131.5 M395.8,90.7L429.6,123.1 M408.1,82.3L441.6,114.7 M420.3,74.0L453.7,106.3 M432.6,65.7L465.7,97.9 M444.9,57.3L477.8,89.6 M457.2,49.0L489.8,81.2 M469.4,40.7L501.9,72.8 M481.7,32.3L513.9,64.4" stroke="#e4cf9f" stroke-width="4.4" stroke-linecap="butt"/>
            <polygon points="52,324 494,24 526,56 92,358" fill="none" stroke="#f0dfb8" stroke-width="2.2" stroke-linejoin="round"/>
            <!-- Matte-charcoal top rail with NVLink bridge cover seams & stamped model text -->
            <polygon points="28,305 465,8 494,24 52,324" fill="#1a1d26" stroke="#d5bc89" stroke-width="2.2" stroke-linejoin="round"/>
            <path d="M104,254 L126,271 M190,196 L212,213 M276,138 L298,155 M362,79 L384,96" stroke="#625a48" stroke-width="1.6"/>
            <text id="jackpotRailModel" x="62" y="305" fill="#e6d2a4" font-family="ui-monospace,SFMono-Regular,Menlo,monospace" font-size="14" font-weight="700" letter-spacing="1.2" transform="rotate(-34.2 62 305)">G4</text>
            <text x="418" y="62" fill="#e6d2a4" font-family="ui-sans-serif,system-ui,-apple-system,sans-serif" font-size="15" font-weight="800" letter-spacing="1.6" transform="rotate(-34.2 418 62)">NVIDIA</text>
          </svg>
        </div>
        <div class="colab-holo-foot">
          <div id="jackpotGpuTitle" class="colab-holo-gpu colab-holo-foil-text colab-mono">G4</div>
          <div id="jackpotGpuSpec" class="colab-holo-spec colab-holo-foil-text colab-mono">NVIDIA RTX PRO 6000</div>
        </div>
        <div class="colab-holo-shine"></div>
        <div class="colab-holo-glare"></div>
      </div>
    </div>
  </div>
</div>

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
    hmMonths: ['1月','2月','3月','4月','5月','6月','7月','8月','9月','10月','11月','12月'],
    hmDays: { 1: '一', 3: '三', 5: '五' },
    previewCardTitle: '预览顶级卡（G4 / A100 / H100）',
    noModelLoaded: '未加载模型',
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
    oauthReady: '已连接 Google Colab', oauthDisconnected: '已断开授权',
    placeholders: {
      vllm: 'Qwen/Qwen3-32B',
      sglang: 'deepseek-ai/DeepSeek-R1-Distill-Qwen-32B',
      ollama: 'gemma3:27b',
      custom: 'python3 -m your_server --host 127.0.0.1 --port 8000'
    }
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
    hmMonths: ['Jan','Feb','Mar','Apr','May','Jun','Jul','Aug','Sep','Oct','Nov','Dec'],
    hmDays: { 1: 'Mon', 3: 'Wed', 5: 'Fri' },
    previewCardTitle: 'Preview GPU card (G4 / A100 / H100)',
    noModelLoaded: 'No model loaded',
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
    oauthReady: 'Connected to Google Colab', oauthDisconnected: 'Disconnected',
    placeholders: {
      vllm: 'Qwen/Qwen3-32B',
      sglang: 'deepseek-ai/DeepSeek-R1-Distill-Qwen-32B',
      ollama: 'gemma3:27b',
      custom: 'python3 -m your_server --host 127.0.0.1 --port 8000'
    }
  }
};

const KEY_STORAGE = 'colab_gpu_mgmt_key';
let lang = detectLang();
let currentRunner = 'vllm';
let lastState = null;
let lastUsage = null;
let lastUsageVersion = -1;
let seenNoticeSeq = null;
let celebratedEndpoint = '';
let jackpotTimer = null;
let pollTimer = null;
let statusReqSeq = 0;
let usageReqSeq = 0;
let gpuOptions = DEFAULT_GPUS;
let gpuOptionsSig = '';
let idleTouched = false;

function detectLang() {
  try {
    const saved = localStorage.getItem('cli-proxy-language') || '';
    if (saved.toLowerCase().indexOf('en') !== -1) return 'en';
    if (saved.toLowerCase().indexOf('zh') !== -1) return 'zh';
  } catch (e) {}
  return (navigator.language || '').toLowerCase().startsWith('zh') ? 'zh' : 'en';
}

function t(k) { return I18N[lang][k] || k; }

function closeAllDropdowns() {
  document.querySelectorAll('.colab-dropdown.open').forEach(d => {
    d.classList.remove('open');
    const menu = d.querySelector('.colab-dropdown-menu');
    const btn = d.querySelector('.colab-dropdown-trigger');
    if (menu) menu.classList.add('colab-hidden');
    if (btn) btn.setAttribute('aria-expanded', 'false');
  });
}

function toggleDropdown(id) {
  const el = document.getElementById(id);
  const wasOpen = el.classList.contains('open');
  closeAllDropdowns();
  if (!wasOpen) {
    el.classList.add('open');
    el.querySelector('.colab-dropdown-menu').classList.remove('colab-hidden');
    el.querySelector('.colab-dropdown-trigger').setAttribute('aria-expanded', 'true');
  }
}

function renderDropdown(dropId, inputId, labelId, menuId, options, selectedId) {
  const input = document.getElementById(inputId);
  const val = selectedId || input.value || (options[0] && options[0].id) || '';
  input.value = val;
  const active = options.find(o => o.id === val) || options[0];
  if (active) {
    input.value = active.id;
    document.getElementById(labelId).textContent = active.label;
  }
  const menu = document.getElementById(menuId);
  menu.innerHTML = '';
  options.forEach(opt => {
    const item = document.createElement('button');
    item.type = 'button';
    item.className = 'colab-dropdown-item' + (opt.id === input.value ? ' selected' : '');
    item.setAttribute('role', 'option');
    item.setAttribute('aria-selected', opt.id === input.value ? 'true' : 'false');
    item.textContent = opt.label;
    item.onclick = () => {
      renderDropdown(dropId, inputId, labelId, menuId, options, opt.id);
      closeAllDropdowns();
    };
    menu.appendChild(item);
  });
}

function populateGPUs(list) {
  const next = (list && list.length) ? list : DEFAULT_GPUS;
  const sig = JSON.stringify(next);
  if (sig === gpuOptionsSig) return; // rebuild the menu only when the catalog changes
  gpuOptionsSig = sig;
  gpuOptions = next;
  renderDropdown('gpuDropdown', 'gpuSelect', 'gpuTriggerLabel', 'gpuMenu', gpuOptions);
}

document.addEventListener('click', (ev) => {
  if (!ev.target.closest('.colab-dropdown')) closeAllDropdowns();
  if (!ev.target.closest('#usageChartWrap')) {
    const tip = document.getElementById('usageTip');
    if (tip) tip.classList.remove('show');
  }
});
document.addEventListener('keydown', (ev) => {
  if (ev.key === 'Escape') {
    closeAllDropdowns();
    closeModal('oauthModal');
    closeModal('keyModal');
    closeJackpotCard();
  }
});
window.addEventListener('storage', (ev) => {
  // Logged in to CPA in another tab: pick the new session up without a reload.
  if (ev.key === CPA_AUTH_STORAGE && getMgmtKey() && !lastState) refreshStatus(true);
  if (ev.key === 'cli-proxy-language') {
    const next = detectLang();
    if (next !== lang) {
      lang = next;
      applyI18n();
      if (lastUsage) renderUsage(lastUsage);
    }
  }
});

function applyI18n() {
  document.getElementById('btnKey').textContent = t('key');
  document.getElementById('lblVmCard').textContent = t('vmCard');
  document.getElementById('lblModelCard').textContent = t('modelCard');
  document.getElementById('lblGpu').textContent = t('gpu');
  document.getElementById('lblIdleMin').textContent = t('idleMin');
  document.getElementById('btnStartVm').textContent = t('startVm');
  document.getElementById('btnCancelVm').textContent = t('cancelVm');
  document.getElementById('btnStopVm').textContent = t('stopVm');
  document.getElementById('lblModelEmptyTitle').textContent = t('modelEmptyTitle');
  document.getElementById('lblModelEmptyDesc').textContent = t('modelEmptyDesc');
  document.getElementById('lblRunner').textContent = t('runner');
  document.getElementById('lblModel').textContent = t('model');
  document.getElementById('lblCommand').textContent = t('cmd');
  document.getElementById('lblCustomModel').textContent = t('customModel');
  document.getElementById('lblModality').textContent = t('modality');
  document.getElementById('advSummary').textContent = t('adv');
  document.getElementById('lblPort').textContent = t('port');
  document.getElementById('lblExtraArgs').textContent = t('extraArgs');
  document.getElementById('lblHfToken').textContent = t('hfToken');
  document.getElementById('btnSyncModels').textContent = t('resync');
  document.getElementById('btnStopModel').textContent = t('unloadModel');
  document.getElementById('btnCancelModel').textContent = t('cancelModel');
  document.getElementById('lblUsageCard').textContent = t('usageCard');
  document.getElementById('lblUsageDetails').textContent = t('usageDetails');
  document.getElementById('btnPreviewCard').title = t('previewCardTitle');
  document.getElementById('lblLogs').textContent = t('logs');
  document.getElementById('mKeyTitle').textContent = t('mgmtKeyTitle');
  document.getElementById('lblMgmtKey').textContent = t('mgmtKeyLabel');
  document.getElementById('btnKeyCancel').textContent = t('cancel');
  document.getElementById('btnKeySave').textContent = t('save');
  document.getElementById('btnGenAuth').textContent = t('genAuth');
  document.getElementById('btnDisconnect').textContent = t('disconnect');
  document.getElementById('lblOauthCode').textContent = t('oauthCode');
  document.getElementById('btnOauthCancel').textContent = t('cancel');
  document.getElementById('btnOauthSubmit').textContent = t('submit');
  document.getElementById('modelInput').placeholder = I18N[lang].placeholders[currentRunner] || '';
  document.getElementById('cmdInput').placeholder = I18N[lang].placeholders.custom;
  if (!lastState) {
    document.getElementById('phaseBadge').textContent = t('phases').idle;
    document.getElementById('btnCleanup').textContent = t('cleanup');
    document.getElementById('btnStartModel').textContent = t('loadModel');
  } else {
    renderState(lastState);
  }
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
    const key = st && typeof st.managementKey === 'string' ? st.managementKey.trim() : '';
    return key;
  } catch (e) { return ''; }
}

function getSavedKey() {
  try {
    return localStorage.getItem(KEY_STORAGE)
      || sessionStorage.getItem('colab-gpu-cpa-mgmt-key')
      || localStorage.getItem('colab-gpu-cpa-mgmt-key')
      || '';
  } catch (e) { return ''; }
}

// The CPA login wins over a key typed into this panel earlier; a key the server rejected is
// skipped so a stale one never loops the key dialog.
function getMgmtKey() {
  const candidates = [getCPALoginKey(), getSavedKey()];
  for (const k of candidates) {
    if (k && !rejectedKeys.has(k)) return k;
  }
  return '';
}

function toast(msg, ms) {
  const el = document.getElementById('toast');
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

function setRunner(r) {
  currentRunner = r;
  document.querySelectorAll('.colab-runner-bar button').forEach(b => {
    const active = b.dataset.runner === r;
    b.classList.toggle('btn-primary', active);
    b.classList.toggle('btn-secondary', !active);
  });
  const isCustom = r === 'custom';
  document.getElementById('stdFields').classList.toggle('colab-hidden', isCustom);
  document.getElementById('customFields').classList.toggle('colab-hidden', !isCustom);
  document.getElementById('extraArgsField').classList.toggle('colab-hidden', isCustom || r === 'ollama');
  document.getElementById('modelInput').placeholder = I18N[lang].placeholders[r] || '';
  const portEl = document.getElementById('portInput');
  if (!portEl.value || portEl.value === '8000' || portEl.value === '11434') {
    portEl.value = r === 'ollama' ? '11434' : '8000';
  }
}

function openModal(id) { document.getElementById(id).classList.remove('colab-hidden'); }
function closeModal(id) { document.getElementById(id).classList.add('colab-hidden'); }

function openKeyModal() {
  document.getElementById('mgmtKeyInput').value = getSavedKey();
  openModal('keyModal');
  setTimeout(() => document.getElementById('mgmtKeyInput').focus(), 40);
}

function saveMgmtKey() {
  const v = document.getElementById('mgmtKeyInput').value.trim();
  try { localStorage.setItem(KEY_STORAGE, v); } catch (e) {}
  rejectedKeys.delete(v);
  closeModal('keyModal');
  refreshStatus(true);
}

function openOAuthModal() {
  document.getElementById('btnDisconnect').classList.toggle('colab-hidden', !(lastState && lastState.authorized));
  openModal('oauthModal');
}

async function withBusy(btnId, fn) {
  const btn = btnId ? document.getElementById(btnId) : null;
  if (btn && btn.disabled) return;
  if (btn) btn.disabled = true;
  try {
    return await fn();
  } finally {
    if (btn) btn.disabled = false;
  }
}

function copyText(text) {
  if (navigator.clipboard && navigator.clipboard.writeText) {
    return navigator.clipboard.writeText(text).catch(() => copyTextFallback(text));
  }
  return copyTextFallback(text);
}

function copyTextFallback(text) {
  const ta = document.createElement('textarea');
  ta.value = text;
  ta.style.position = 'fixed';
  ta.style.opacity = '0';
  document.body.appendChild(ta);
  ta.select();
  try { document.execCommand('copy'); } catch (e) {}
  document.body.removeChild(ta);
  return Promise.resolve();
}

async function startOAuth() {
  await withBusy('btnGenAuth', async () => {
    try {
      const res = await api('colab/oauth/start', { method: 'POST', body: '{}' });
      if (!res.url || !String(res.url).startsWith('https://')) {
        throw new Error('Invalid OAuth URL');
      }
      const box = document.getElementById('oauthLinkBox');
      box.innerHTML = '';
      const a = document.createElement('a');
      a.href = res.url;
      a.target = '_blank';
      a.rel = 'noopener noreferrer';
      a.textContent = res.url;
      box.appendChild(a);
      box.classList.remove('colab-hidden');
    } catch (e) { toast(e.message); }
  });
}

async function exchangeOAuth() {
  const code = document.getElementById('oauthCodeInput').value.trim();
  if (!code) return;
  await withBusy('btnOauthSubmit', async () => {
    try {
      await api('colab/oauth/exchange', { method: 'POST', body: JSON.stringify({ code }) });
      document.getElementById('oauthCodeInput').value = '';
      document.getElementById('oauthLinkBox').classList.add('colab-hidden');
      closeModal('oauthModal');
      toast(t('oauthReady'));
      refreshStatus(true);
    } catch (e) { toast(e.message); }
  });
}

async function disconnectOAuth() {
  await withBusy('btnDisconnect', async () => {
    try {
      await api('colab/oauth/disconnect', { method: 'POST', body: '{}' });
      closeModal('oauthModal');
      toast(t('oauthDisconnected'));
      refreshStatus(true);
    } catch (e) { toast(e.message); }
  });
}

async function startVM() {
  // Left empty, the server applies the configured idle_shutdown_minutes.
  const idleRaw = document.getElementById('idleInput').value;
  const payload = { gpu: document.getElementById('gpuSelect').value || 'AUTO' };
  if (idleRaw !== '') payload.idle_minutes = Math.max(0, parseInt(idleRaw, 10) || 0);
  await withBusy('btnStartVm', async () => {
    try {
      await api('colab/vm/start', { method: 'POST', body: JSON.stringify(payload) });
      refreshStatus(false);
    } catch (e) { toast(e.message); }
  });
}

async function stopVM() {
  const activeBtn = (lastState && (lastState.phase === 'assigning' || lastState.phase === 'connecting')) ? 'btnCancelVm' : 'btnStopVm';
  await withBusy(activeBtn, async () => {
    try {
      await api('colab/vm/stop', { method: 'POST', body: '{}' });
      refreshStatus(true);
    } catch (e) { toast(e.message); }
  });
}

async function startModel() {
  const isCustom = currentRunner === 'custom';
  const port = parseInt(document.getElementById('portInput').value, 10) || (currentRunner === 'ollama' ? 11434 : 8000);
  const payload = {
    runner: currentRunner,
    model: (isCustom ? document.getElementById('customModelInput').value : document.getElementById('modelInput').value).trim(),
    command: isCustom ? document.getElementById('cmdInput').value.trim() : '',
    port: port,
    modality: document.getElementById('modalitySelect').value || 'chat',
    extra_args: (isCustom || currentRunner === 'ollama') ? '' : document.getElementById('extraArgsInput').value.trim(),
    hf_token: document.getElementById('hfTokenInput').value.trim()
  };
  if (!isCustom && !payload.model) { toast(t('needModel')); return; }
  if (isCustom && !payload.command) { toast(t('needCmd')); return; }
  await withBusy('btnStartModel', async () => {
    try {
      await api('colab/model/start', { method: 'POST', body: JSON.stringify(payload) });
      document.getElementById('hfTokenInput').value = '';
      refreshStatus(false);
    } catch (e) { toast(e.message); }
  });
}

async function stopModel() {
  const activeBtn = (lastState && lastState.phase === 'loading_model') ? 'btnCancelModel' : 'btnStopModel';
  await withBusy(activeBtn, async () => {
    try {
      await api('colab/model/stop', { method: 'POST', body: '{}' });
      refreshStatus(true);
    } catch (e) { toast(e.message); }
  });
}

async function syncModels() {
  await withBusy('btnSyncModels', async () => {
    try {
      await api('colab/sync-models', { method: 'POST', body: '{}' });
      toast(t('synced'));
      refreshStatus(false);
    } catch (e) { toast(e.message); }
  });
}

async function cleanupOrphans() {
  await withBusy('btnCleanup', async () => {
    try {
      const res = await api('colab/cleanup', { method: 'POST', body: '{}' });
      toast(t('cleaned')(res.cleaned || 0));
      refreshStatus(true);
    } catch (e) { toast(e.message); }
  });
}

function addPill(container, text, mono) {
  const sp = document.createElement('span');
  sp.className = 'pill' + (mono ? ' colab-mono' : '');
  sp.textContent = text;
  container.appendChild(sp);
}

function topTierGPUName(gpu) {
  const g = String(gpu || '').toUpperCase().trim();
  if (g === 'G4' || g.startsWith('G4_')) return 'G4';
  if (g === 'H100' || g.startsWith('H100_')) return 'H100';
  if (g === 'A100' || g.startsWith('A100_')) return 'A100';
  return '';
}

const TOP_TIER_PREVIEWS = [
  { gpu: 'G4', hw: { device_name: 'NVIDIA RTX PRO 6000 Blackwell', vram_total_mb: 98304 } },
  { gpu: 'A100', hw: { device_name: 'NVIDIA A100 80GB', vram_total_mb: 81920 } },
  { gpu: 'H100', hw: { device_name: 'NVIDIA H100 80GB', vram_total_mb: 81920 } }
];
let previewCardIdx = 0;

// Damped spring state for organic 60fps card entrance, pointer tilt, showcase sweep, and exit.
const holo = {
  open: false, closing: false, hovering: false, raf: 0, t0: 0, lastTs: 0,
  // current & velocity & target for [rx, ry, px, py, o, scale, ty, overlayAlpha]
  c: { rx: 14, ry: -34, px: 20, py: 25, o: 0, sc: 0.86, ty: 26, oa: 0 },
  v: { rx: 0,  ry: 0,   px: 0,  py: 0,  o: 0, sc: 0,    ty: 0,  oa: 0 },
  g: { rx: 0,  ry: 0,   px: 50, py: 50, o: 1, sc: 1,    ty: 0,  oa: 1 }
};

function wakeHolo() {
  if (!holo.raf) {
    holo.lastTs = 0;
    holo.raf = requestAnimationFrame(stepHoloSpring);
  }
}

function previewTopTierCard() {
  const item = TOP_TIER_PREVIEWS[previewCardIdx % TOP_TIER_PREVIEWS.length];
  previewCardIdx++;
  showJackpotCard(item.gpu, item.hw);
}

function stepHoloSpring(ts) {
  const dt = Math.min(0.032, Math.max(0.008, holo.lastTs ? (ts - holo.lastTs) / 1000 : 0.016));
  holo.lastTs = ts;
  const elapsed = (ts - holo.t0) / 1000;

  // Calm, weighted showcase sweep while open and untouched so the foil glides smoothly
  if (holo.open && !holo.closing && !holo.hovering) {
    const ph = elapsed * 0.95;
    const swX = Math.sin(ph) * 0.68;
    const swY = Math.cos(ph * 0.72) * 0.46;
    holo.g.ry = swX * 13;
    holo.g.rx = -swY * 9;
    holo.g.px = 50 + swX * 36;
    holo.g.py = 50 + swY * 32;
    holo.g.o = 0.95;
  }

  const stiff = holo.closing ? 185 : (holo.hovering ? 195 : 150);
  const damp  = holo.closing ? 25  : (holo.hovering ? 22  : 21);
  let moving = false;

  for (const k in holo.c) {
    const force = (holo.g[k] - holo.c[k]) * stiff;
    holo.v[k] = (holo.v[k] + force * dt) * Math.exp(-damp * dt);
    holo.c[k] += holo.v[k] * dt;
    if (Math.abs(holo.g[k] - holo.c[k]) > 0.004 || Math.abs(holo.v[k]) > 0.004) moving = true;
  }

  const overlay = document.getElementById('jackpotOverlay');
  const stage = document.getElementById('jackpotStage');
  const card = document.getElementById('jackpotCard');
  if (overlay && stage && card) {
    const c = holo.c;
    const bgx = 37 + (c.px / 100) * 26;
    const bgy = 33 + (c.py / 100) * 34;
    const ang = Math.atan2(c.py - 50, c.px - 50) * (180 / Math.PI) + 125;
    const fromCenter = Math.min(1, Math.hypot(c.px - 50, c.py - 50) / 50);
    overlay.style.opacity = Math.max(0, Math.min(1, c.oa)).toFixed(3);
    stage.style.opacity = Math.max(0, Math.min(1, c.oa)).toFixed(3);
    stage.style.transform = 'translate3d(0,' + c.ty.toFixed(2) + 'px,0) scale(' + c.sc.toFixed(4) + ')';
    card.style.setProperty('--rx', c.rx.toFixed(2) + 'deg');
    card.style.setProperty('--ry', c.ry.toFixed(2) + 'deg');
    card.style.setProperty('--px', c.px.toFixed(1) + '%');
    card.style.setProperty('--py', c.py.toFixed(1) + '%');
    card.style.setProperty('--bgx', bgx.toFixed(1) + '%');
    card.style.setProperty('--bgy', bgy.toFixed(1) + '%');
    card.style.setProperty('--ang', ang.toFixed(1) + 'deg');
    card.style.setProperty('--from-center', fromCenter.toFixed(3));
    card.style.setProperty('--o', Math.max(0, Math.min(1, c.o)).toFixed(3));
    card.style.setProperty('--shx', (-c.ry * 1.15).toFixed(1) + 'px');
    card.style.setProperty('--shy', (28 + c.rx * 0.9).toFixed(1) + 'px');
  }

  if (holo.closing && holo.c.oa < 0.015) {
    holo.open = false;
    holo.closing = false;
    holo.raf = 0;
    if (overlay) overlay.classList.add('colab-hidden');
    if (overlay) overlay.classList.remove('active');
    return;
  }
  // Keep animating while settling or during the idle showcase sweep; rest while the pointer
  // holds the card still (pointer events wake the loop again).
  if (moving || (holo.open && !holo.hovering)) {
    holo.raf = requestAnimationFrame(stepHoloSpring);
  } else {
    holo.raf = 0;
  }
}

function showJackpotCard(gpu, hw) {
  const tier = topTierGPUName(gpu) || String(gpu || 'G4').toUpperCase();
  const overlay = document.getElementById('jackpotOverlay');
  const spec = (hw && hw.device_name) || ('NVIDIA ' + tier);
  const rail = document.getElementById('jackpotRailModel');
  if (rail) rail.textContent = tier;
  document.getElementById('jackpotGpuTitle').textContent = tier;
  document.getElementById('jackpotGpuSpec').textContent = spec;
  document.getElementById('jackpotVram').textContent = (hw && hw.vram_total_mb > 0)
    ? ((hw.vram_total_mb / 1024).toFixed(0) + ' GB VRAM')
    : 'GPU';

  clearTimeout(jackpotTimer);
  overlay.classList.remove('colab-hidden');
  overlay.classList.add('active');

  holo.open = true;
  holo.closing = false;
  holo.hovering = false;
  holo.t0 = performance.now();
  holo.lastTs = holo.t0;
  // Critically-damped physical reveal (no cartoonish overshoot)
  holo.c = { rx: 9, ry: -24, px: 14, py: 20, o: 0.3, sc: 0.91, ty: 18, oa: 0 };
  holo.v = { rx: 0, ry: 0,   px: 0,  py: 0,  o: 0,   sc: 0,    ty: 0,  oa: 0 };
  holo.g = { rx: 0, ry: 0,   px: 50, py: 50, o: 0.95, sc: 1,   ty: 0,  oa: 1 };
  if (!holo.raf) holo.raf = requestAnimationFrame(stepHoloSpring);

  jackpotTimer = setTimeout(closeJackpotCard, 5200);
}

function closeJackpotCard() {
  if (!holo.open || holo.closing) return;
  clearTimeout(jackpotTimer);
  holo.closing = true;
  holo.hovering = false;
  holo.g = { rx: -6, ry: 12, px: 84, py: 22, o: 0, sc: 0.94, ty: -12, oa: 0 };
  if (!holo.raf) {
    holo.lastTs = performance.now();
    holo.raf = requestAnimationFrame(stepHoloSpring);
  }
}

(function bindHoloTilt() {
  const card = document.getElementById('jackpotCard');
  if (!card) return;
  const updateFromPointer = (ev) => {
    if (!holo.open || holo.closing) return;
    const r = card.getBoundingClientRect();
    const px = Math.max(0, Math.min(100, ((ev.clientX - r.left) / r.width) * 100));
    const py = Math.max(0, Math.min(100, ((ev.clientY - r.top) / r.height) * 100));
    holo.g.ry = -((px - 50) / 3.0);
    holo.g.rx = (py - 50) / 3.2;
    holo.g.px = px;
    holo.g.py = py;
    holo.g.o = 1;
    holo.g.sc = 1.03;
    wakeHolo();
  };
  card.addEventListener('pointerenter', (ev) => {
    clearTimeout(jackpotTimer);
    holo.hovering = true;
    updateFromPointer(ev);
  });
  card.addEventListener('pointermove', updateFromPointer);
  card.addEventListener('pointerleave', () => {
    if (!holo.open || holo.closing) return;
    holo.hovering = false;
    holo.g.sc = 1;
    holo.t0 = performance.now();
    wakeHolo();
    clearTimeout(jackpotTimer);
    jackpotTimer = setTimeout(closeJackpotCard, 1800);
  });
})();

function renderState(s) {
  const prevState = lastState;
  lastState = s;
  const p = s.phase || 'idle';
  const vmBooting = (p === 'assigning' || p === 'connecting');
  const vmAlive = !!s.vm_running;
  const modelLoading = (p === 'loading_model');
  const modelReady = (p === 'ready');

  // Trigger Polychrome card easter egg ONLY on a live transition into a top-tier GPU (G4 / A100 / H100)
  if (vmAlive && s.endpoint) {
    if (!prevState) {
      // Already running when page opened — mark seen so refresh never re-triggers
      celebratedEndpoint = s.endpoint;
    } else if (!prevState.vm_running && celebratedEndpoint !== s.endpoint) {
      celebratedEndpoint = s.endpoint;
      if (topTierGPUName(s.gpu)) {
        showJackpotCard(s.gpu, s.hardware);
      }
    }
  }

  // Header status badge (native CPA .status-badge — surfaces pending releases clearly)
  const badge = document.getElementById('phaseBadge');
  const pendingRel = (p === 'idle' && s.orphan_count > 0);
  badge.textContent = pendingRel ? t('pendingRelease')(s.orphan_count) : (t('phases')[p] || p);
  badge.className = 'status-badge ' + (
    modelReady ? 'success'
    : (p === 'online' || vmBooting || modelLoading || p === 'stopping' || pendingRel) ? 'warning'
    : 'muted'
  );

  // Transient notice toast: only shown for new events during this session, never resurrected on page refresh
  const seq = s.notice_seq || 0;
  if (seenNoticeSeq === null) {
    seenNoticeSeq = seq;
  } else if (seq > seenNoticeSeq && s.notice) {
    seenNoticeSeq = seq;
    toast(s.notice, 5500);
  }

  // CU balance pill
  const cuPill = document.getElementById('cuPill');
  if (s.ccu && typeof s.ccu.currentBalance === 'number') {
    cuPill.textContent = s.ccu.currentBalance.toFixed(1) + ' CU'
      + (s.ccu.consumptionRateHourly > 0 ? (' · ' + s.ccu.consumptionRateHourly.toFixed(1) + '/h') : '');
    cuPill.classList.remove('colab-hidden');
  } else {
    cuPill.classList.add('colab-hidden');
  }

  document.getElementById('btnOAuth').textContent = s.authorized ? t('oauthConnected') : t('oauthMissing');
  const cleanBtn = document.getElementById('btnCleanup');
  cleanBtn.textContent = s.orphan_count > 0 ? (t('cleanup') + ' · ' + t('pendingRelease')(s.orphan_count)) : t('cleanup');
  const extPill = document.getElementById('extPill');
  extPill.textContent = s.external_vms > 0 ? t('externalVms')(s.external_vms) : '';
  extPill.classList.toggle('colab-hidden', !(s.external_vms > 0));

  // Idle auto-stop field follows the configured default until the user edits it
  const idleEl = document.getElementById('idleInput');
  if (!idleTouched && typeof s.default_idle_minutes === 'number') idleEl.value = String(s.default_idle_minutes);

  // Refresh usage history only when a new session was recorded
  const uVer = typeof s.usage_version === 'number' ? s.usage_version : 0;
  if (uVer !== lastUsageVersion) {
    lastUsageVersion = uVer;
    fetchUsage();
  }

  // GPU catalog
  if (s.gpus && s.gpus.length) populateGPUs(s.gpus);

  // Stage 1: GPU Instance Card
  const vmStopping = (p === 'stopping');
  document.getElementById('vmForm').classList.toggle('colab-hidden', vmBooting || vmAlive || vmStopping);
  document.getElementById('vmBootRow').classList.toggle('colab-hidden', !vmBooting && !vmStopping);
  document.getElementById('vmActiveRow').classList.toggle('colab-hidden', !vmAlive);
  document.getElementById('btnCancelVm').classList.toggle('colab-hidden', !vmBooting);
  document.getElementById('btnStopVm').classList.toggle('colab-hidden', !vmAlive);

  if (vmBooting || vmStopping) {
    document.getElementById('vmBootText').textContent = vmStopping ? t('vmStopping') : (p === 'assigning' ? t('vmAssigning') : t('vmConnecting'));
    document.getElementById('vmBootSub').textContent = s.gpu ? ('GPU: ' + s.gpu) : '';
  }

  if (vmAlive) {
    const hw = s.hardware;
    document.getElementById('vmHwName').textContent = (hw && hw.device_name) || s.gpu || 'Colab VM';
    document.getElementById('vmHwEndpoint').textContent = s.endpoint ? ('Endpoint: ' + s.endpoint) : '';
    const pills = document.getElementById('vmHwPills');
    pills.innerHTML = '';
    if (s.gpu) addPill(pills, s.gpu, true);
    if (hw && hw.vram_total_mb > 0) {
      addPill(pills, (hw.vram_used_mb / 1024).toFixed(1) + ' / ' + (hw.vram_total_mb / 1024).toFixed(1) + ' GB VRAM', true);
      if (hw.temp_c > 0) addPill(pills, hw.temp_c + '°C · ' + hw.util_pct + '%', true);
    }
    if (s.idle_minutes > 0 && s.idle_remaining_sec > 0) {
      addPill(pills, t('idleLeft')(Math.ceil(s.idle_remaining_sec / 60)), false);
    }
  }

  // Stage 2: Model Service Card
  document.getElementById('modelEmpty').classList.toggle('colab-hidden', vmAlive);
  document.getElementById('modelActiveArea').classList.toggle('colab-hidden', !vmAlive);
  document.getElementById('modelHeaderActions').classList.toggle('colab-hidden', !modelReady);
  document.getElementById('modelLoadingRow').classList.toggle('colab-hidden', !modelLoading);
  document.getElementById('modelForm').classList.toggle('colab-hidden', modelLoading);

  if (modelLoading) {
    document.getElementById('modelLoadingText').textContent = t('modelLoading');
    document.getElementById('modelLoadingSub').textContent = [s.runner, s.model, s.port ? (':' + s.port) : ''].filter(Boolean).join(' · ');
  }

  const liveList = document.getElementById('liveModelsList');
  if (modelReady && s.live_models && s.live_models.length) {
    liveList.innerHTML = '';
    s.live_models.forEach(m => {
      const row = document.createElement('div');
      row.className = 'item-row';
      const meta = document.createElement('div');
      meta.className = 'item-meta';
      const title = document.createElement('div');
      title.className = 'item-title colab-mono';
      title.textContent = m.id;
      const sub = document.createElement('div');
      sub.className = 'item-subtitle';
      sub.textContent = [s.runner, s.port ? ('127.0.0.1:' + s.port) : '', m.type].filter(Boolean).join(' · ');
      meta.appendChild(title);
      meta.appendChild(sub);

      const actions = document.createElement('div');
      actions.className = 'item-actions';
      const cpBtn = document.createElement('button');
      cpBtn.type = 'button';
      cpBtn.className = 'btn btn-secondary btn-sm';
      cpBtn.textContent = t('copyId');
      cpBtn.onclick = () => {
        copyText(m.id).then(() => toast(t('copied') + ': ' + m.id));
      };
      actions.appendChild(cpBtn);

      row.appendChild(meta);
      row.appendChild(actions);
      liveList.appendChild(row);
    });
    liveList.classList.remove('colab-hidden');
  } else {
    liveList.classList.add('colab-hidden');
  }

  document.getElementById('btnStartModel').textContent = modelReady ? t('switchModel') : t('loadModel');

  // Logs (preserve user scroll position unless already near bottom)
  const logsCard = document.getElementById('logsCard');
  if (s.logs && s.logs.length) {
    const wasHidden = logsCard.classList.contains('colab-hidden');
    logsCard.classList.remove('colab-hidden');
    document.getElementById('logsCount').textContent = String(s.logs.length);
    const box = document.getElementById('logBox');
    const atBottom = wasHidden || (box.scrollHeight - box.scrollTop - box.clientHeight < 36);
    box.textContent = s.logs.join('\n');
    if (atBottom) box.scrollTop = box.scrollHeight;
    if (vmBooting || modelLoading) {
      document.getElementById('logsDetails').open = true;
    }
  } else {
    logsCard.classList.add('colab-hidden');
  }

  schedulePoll(vmBooting || modelLoading || vmStopping ? 2000 : ((vmAlive || s.orphan_count > 0) ? 10000 : 20000));
}

function emptyUsageReport() {
  const daily = [];
  const now = new Date();
  const span = 52 * 7 + now.getDay() + 1;
  for (let i = span - 1; i >= 0; i--) {
    const d = new Date(now.getFullYear(), now.getMonth(), now.getDate() - i);
    const yyyy = d.getFullYear();
    const mm = String(d.getMonth() + 1).padStart(2, '0');
    const dd = String(d.getDate()).padStart(2, '0');
    daily.push({ date: yyyy + '-' + mm + '-' + dd, cu: 0, sessions: 0, duration_sec: 0 });
  }
  return { days: 365, today_cu: 0, range_cu: 0, total_cu: 0, session_count: 0, total_sessions: 0, daily: daily, sessions: [] };
}

function formatDuration(sec) {
  sec = Math.max(0, Math.floor(sec || 0));
  if (sec < 60) return sec + 's';
  const m = Math.floor(sec / 60);
  if (m < 60) return m + 'm';
  const h = Math.floor(m / 60);
  const rm = m % 60;
  return rm > 0 ? (h + 'h ' + rm + 'm') : (h + 'h');
}

function formatShortTime(iso) {
  if (!iso) return '';
  const d = new Date(iso);
  if (isNaN(d.getTime())) return iso;
  const mm = String(d.getMonth() + 1).padStart(2, '0');
  const dd = String(d.getDate()).padStart(2, '0');
  const hh = String(d.getHours()).padStart(2, '0');
  const mi = String(d.getMinutes()).padStart(2, '0');
  return mm + '-' + dd + ' ' + hh + ':' + mi;
}

function formatClock(iso) {
  if (!iso) return '';
  const d = new Date(iso);
  if (isNaN(d.getTime())) return '';
  return String(d.getHours()).padStart(2, '0') + ':' + String(d.getMinutes()).padStart(2, '0');
}

async function fetchUsage() {
  if (!getMgmtKey()) {
    renderUsage(emptyUsageReport());
    return;
  }
  const reqId = ++usageReqSeq;
  try {
    const tz = new Date().getTimezoneOffset();
    const rep = await api('colab/usage?days=365&tz=' + tz);
    if (reqId !== usageReqSeq) return;
    renderUsage(rep);
  } catch (e) {
    if (reqId === usageReqSeq && !lastUsage) renderUsage(emptyUsageReport());
  }
}

function renderUsage(rep) {
  lastUsage = rep || emptyUsageReport();
  const r = lastUsage;
  const pills = document.getElementById('usagePills');
  pills.innerHTML = '';
  const totalCU = typeof r.total_cu === 'number' ? r.total_cu : (r.range_cu || 0);
  const totalRuns = typeof r.total_sessions === 'number' ? r.total_sessions : (r.session_count || 0);
  addPill(pills, t('usageToday')((r.today_cu || 0).toFixed(2)), true);
  addPill(pills, t('usageTotal')(totalCU.toFixed(2)), true);
  addPill(pills, t('usageRuns')(totalRuns), false);

  renderUsageHeatmap(r.daily || []);

  const details = document.getElementById('usageDetails');
  const countEl = document.getElementById('usageDetailsCount');
  const list = document.getElementById('usageSessions');
  const sessions = r.sessions || [];
  countEl.textContent = String(sessions.length);
  if (!sessions.length) {
    details.classList.add('colab-hidden');
    details.open = false;
    list.innerHTML = '';
    return;
  }
  details.classList.remove('colab-hidden');
  list.innerHTML = '';
  const reasons = t('stopReasons') || {};
  sessions.forEach(s => {
    const row = document.createElement('div');
    row.className = 'item-row';

    const meta = document.createElement('div');
    meta.className = 'item-meta';

    const title = document.createElement('div');
    title.className = 'item-title';
    const gpuLabel = s.device_name ? (s.device_name + (s.gpu && !s.device_name.includes(s.gpu) ? (' (' + s.gpu + ')') : '')) : (s.gpu || 'Colab VM');
    const modelLabel = (s.models && s.models.length) ? s.models.join(', ') : t('noModelLoaded');
    title.textContent = gpuLabel + ' · ' + modelLabel;

    const sub = document.createElement('div');
    sub.className = 'item-subtitle';
    const reasonText = reasons[s.stop_reason] || s.stop_reason || '';
    const timeRange = formatShortTime(s.started_at) + (s.ended_at ? (' – ' + formatClock(s.ended_at)) : '');
    sub.textContent = [timeRange, formatDuration(s.duration_sec), reasonText].filter(Boolean).join(' · ');

    meta.appendChild(title);
    meta.appendChild(sub);

    const actions = document.createElement('div');
    actions.className = 'item-actions';
    const cuText = (s.estimated ? '~' : '') + (s.cu_used || 0).toFixed(2) + ' CU';
    addPill(actions, cuText, true);

    row.appendChild(meta);
    row.appendChild(actions);
    list.appendChild(row);
  });
}

function heatmapColor(level) {
  return 'var(--colab-hm-' + level + ')';
}

function renderUsageHeatmap(daily) {
  const svg = document.getElementById('usageChart');
  const tip = document.getElementById('usageTip');
  const wrap = document.getElementById('usageChartWrap');
  const NS = 'http://www.w3.org/2000/svg';
  svg.innerHTML = '';
  if (!daily || !daily.length) return;

  const parseLocalDate = (ymd) => {
    const p = String(ymd || '').split('-');
    return new Date(parseInt(p[0], 10) || 2026, (parseInt(p[1], 10) || 1) - 1, parseInt(p[2], 10) || 1);
  };

  // Fixed-pixel tactile blocks (react-activity-calendar / kibo-ui geometry):
  // never shrink 1 full year into microscopic specks; fit exact full Sunday-aligned recent weeks edge-to-edge.
  const blockMargin = 5;
  const padL = 28;
  const padT = 22;
  const availW = Math.max(300, (wrap.clientWidth || 800) - padL);
  const maxCols = Math.max(12, Math.min(36, Math.floor((availW + blockMargin) / (18 + blockMargin))));

  // Group daily entries into Sunday-aligned weeks, then keep the most recent maxCols weeks
  const allWeeks = [];
  let curWeek = new Array(7).fill(null);
  daily.forEach((d, idx) => {
    const dow = parseLocalDate(d.date).getDay();
    if (dow === 0 && idx > 0) {
      allWeeks.push(curWeek);
      curWeek = new Array(7).fill(null);
    }
    curWeek[dow] = d;
  });
  if (curWeek.some(Boolean)) allWeeks.push(curWeek);

  const weeks = allWeeks.slice(-maxCols);
  const cols = weeks.length;
  // Distribute sub-column remainder cleanly so right edge aligns flush with the card header
  const blockSize = Math.max(16, Math.min(20, (availW - (cols - 1) * blockMargin) / cols));
  const blockRadius = Math.round(blockSize * 0.24 * 10) / 10;
  const step = blockSize + blockMargin;
  const gridW = cols * step - blockMargin;
  const W = Math.round(padL + gridW);
  const H = Math.ceil(padT + 7 * step - blockMargin + 2);

  svg.setAttribute('width', String(W));
  svg.setAttribute('height', String(H));
  svg.setAttribute('viewBox', '0 0 ' + W + ' ' + H);

  // Compute intensity levels across visible window
  let maxCU = 0;
  weeks.forEach(w => w.forEach(d => { if (d && d.cu > maxCU) maxCU = d.cu; }));
  const levelFor = (v) => {
    if (!(v > 0)) return 0;
    const ratio = v / Math.max(maxCU, 0.5);
    if (ratio <= 0.25) return 1;
    if (ratio <= 0.50) return 2;
    if (ratio <= 0.75) return 3;
    return 4;
  };

  const el = (tag, attrs) => {
    const node = document.createElementNS(NS, tag);
    for (const k in attrs) node.setAttribute(k, String(attrs[k]));
    return node;
  };

  // Weekday axis labels (Mon / Wed / Fri) vertically centered on their rows
  const dayLabels = t('hmDays') || {};
  [1, 3, 5].forEach(row => {
    const lbl = el('text', {
      x: padL - 8,
      y: padT + row * step + blockSize / 2,
      'text-anchor': 'end',
      'dominant-baseline': 'central',
      fill: 'var(--text-tertiary)',
      'font-size': 11.5
    });
    lbl.textContent = dayLabels[row] || '';
    svg.appendChild(lbl);
  });

  // Month labels using grubersjoe/react-activity-calendar getMonthLabels() minWeeks=3 guard
  const months = t('hmMonths') || [];
  const rawMonths = [];
  weeks.forEach((w, weekIndex) => {
    const first = w.find(Boolean);
    if (!first) return;
    const mIdx = parseLocalDate(first.date).getMonth();
    const label = months[mIdx] || String(mIdx + 1);
    const prev = rawMonths[rawMonths.length - 1];
    if (weekIndex === 0 || !prev || prev.label !== label) {
      rawMonths.push({ weekIndex: weekIndex, label: label });
    }
  });
  const minWeeks = 3;
  rawMonths.filter((m, idx, arr) => {
    if (idx === 0) return arr.length === 1 || (arr[1].weekIndex - m.weekIndex >= minWeeks);
    if (idx === arr.length - 1) return (cols - m.weekIndex) >= minWeeks;
    return true;
  }).forEach(m => {
    const ml = el('text', {
      x: padL + m.weekIndex * step,
      y: 2,
      'dominant-baseline': 'hanging',
      fill: 'var(--text-tertiary)',
      'font-size': 11.5
    });
    ml.textContent = m.label;
    svg.appendChild(ml);
  });

  // Render crisp fixed-pixel rounded squares grouped by week column
  weeks.forEach((w, col) => {
    w.forEach((d, row) => {
      if (!d) return;
      const x = padL + col * step;
      const y = padT + row * step;
      const val = d.cu || 0;
      const lv = levelFor(val);
      const sq = el('rect', {
        x: x, y: y, width: blockSize, height: blockSize,
        rx: blockRadius, ry: blockRadius,
        fill: heatmapColor(lv),
        stroke: 'var(--colab-hm-border)',
        'stroke-width': 1,
        class: 'colab-hm-cell'
      });

      const showTip = () => {
        const sqRect = sq.getBoundingClientRect();
        const wrapRect = wrap.getBoundingClientRect();
        const px = sqRect.left - wrapRect.left + sqRect.width / 2;
        const py = sqRect.top - wrapRect.top;
        tip.textContent = d.date + ' · ' + val.toFixed(2) + ' CU'
          + (d.sessions > 0 ? (' · ' + d.sessions + 'x · ' + formatDuration(d.duration_sec)) : '');
        const half = Math.ceil((tip.offsetWidth || 160) / 2) + 10;
        tip.style.left = Math.max(half, Math.min(wrap.clientWidth - half, px)) + 'px';
        tip.style.top = Math.max(28, py) + 'px';
        tip.classList.add('show');
      };
      const hideTip = () => tip.classList.remove('show');
      sq.addEventListener('mouseenter', showTip);
      sq.addEventListener('mouseleave', hideTip);
      sq.addEventListener('click', showTip);
      svg.appendChild(sq);
    });
  });
}

(function bindHeatmapResize() {
  const wrap = document.getElementById('usageChartWrap');
  if (!wrap) return;
  let lastW = 0;
  const onResize = () => {
    const w = Math.round(wrap.clientWidth || 0);
    if (w > 0 && Math.abs(w - lastW) >= 16) {
      lastW = w;
      if (lastUsage && lastUsage.daily) renderUsageHeatmap(lastUsage.daily);
    }
  };
  if (typeof ResizeObserver !== 'undefined') {
    new ResizeObserver(onResize).observe(wrap);
  } else {
    window.addEventListener('resize', onResize);
  }
})();

function schedulePoll(ms) {
  clearTimeout(pollTimer);
  pollTimer = setTimeout(() => refreshStatus(false), ms);
}

async function refreshStatus(force) {
  if (!getMgmtKey()) {
    schedulePoll(15000);
    return;
  }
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

function bindEnter(id, fn) {
  const el = document.getElementById(id);
  if (el) el.addEventListener('keydown', (ev) => { if (ev.key === 'Enter') { ev.preventDefault(); fn(); } });
}

document.addEventListener('visibilitychange', () => {
  if (!document.hidden && getMgmtKey()) refreshStatus(true);
});

bindEnter('mgmtKeyInput', saveMgmtKey);
bindEnter('oauthCodeInput', exchangeOAuth);
bindEnter('idleInput', startVM);
document.getElementById('idleInput').addEventListener('input', () => { idleTouched = true; });
bindEnter('modelInput', startModel);
bindEnter('cmdInput', startModel);
bindEnter('customModelInput', startModel);
bindEnter('extraArgsInput', startModel);

populateGPUs(DEFAULT_GPUS);
renderDropdown('modalityDropdown', 'modalitySelect', 'modalityTriggerLabel', 'modalityMenu', MODALITY_OPTIONS, 'chat');
applyI18n();
setRunner('vllm');
renderUsage(emptyUsageReport());
if (getMgmtKey()) {
  refreshStatus(true);
}
</script>
</body>
</html>`
