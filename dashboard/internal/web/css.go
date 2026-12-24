package web

const css = `
:root,
[data-theme="dark"] {
  --bg: #07090d;
  --surface: #0e131b;
  --card: #121822;
  --border: #1e2736;
  --border-hi: #314158;
  --track: #1b2432;
  --text: #eef3fa;
  --muted: #8a9bb2;
  --accent: #3ddc97;
  --pwr-dis: #f1f5f9;
  --pwr-chg: #3ddc97;
  --rpm-arc: #58a6ff;
  --warn: #f0be48;
  --fault: #ff5c5c;
  --charge: #4da3ff;
  --tint-ok: rgba(61, 220, 151, 0.12);
  --tint-warn: rgba(240, 190, 72, 0.14);
  --tint-fault: rgba(255, 92, 92, 0.16);
  --tint-charge: rgba(77, 163, 255, 0.16);
  --cell-bg: #182130;
  --cell-stale-bg: #0d121a;
  --cell-stale-fg: #4b5a6e;
  --cell-bal-bg: #6e1b1b;
  --cell-bal-fg: #ffd4d4;
  --shadow: 0 10px 30px rgba(0, 0, 0, 0.45);
  --can-dec: #9ec5ff;
}

[data-theme="light"] {
  --bg: #eef2f7;
  --surface: #f7f9fc;
  --card: #ffffff;
  --border: #d5dde8;
  --border-hi: #aebccb;
  --track: #e1e8f0;
  --text: #0f172a;
  --muted: #52647a;
  --accent: #16a34a;
  --pwr-dis: #1e293b;
  --pwr-chg: #16a34a;
  --rpm-arc: #2563eb;
  --warn: #b45309;
  --fault: #dc2626;
  --charge: #2563eb;
  --tint-ok: rgba(22, 163, 74, 0.12);
  --tint-warn: rgba(217, 119, 6, 0.14);
  --tint-fault: rgba(220, 38, 38, 0.13);
  --tint-charge: rgba(37, 99, 235, 0.13);
  --cell-bg: #e8eef6;
  --cell-stale-bg: #f3f6fa;
  --cell-stale-fg: #94a3b8;
  --cell-bal-bg: #dc2626;
  --cell-bal-fg: #ffffff;
  --shadow: 0 10px 28px rgba(15, 23, 42, 0.14);
  --can-dec: #1d4ed8;
}

* { box-sizing: border-box; }
html, body {
  margin: 0; padding: 0;
  background: var(--bg); color: var(--text);
  font-family: ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, sans-serif;
  min-height: 100vh;
  -webkit-tap-highlight-color: transparent;
  user-select: none;
}
.tnum { font-variant-numeric: tabular-nums; }

/* Top Bar */
.top {
  min-height: 64px;
  display: grid;
  grid-template-columns: max-content minmax(0, 1fr) max-content;
  grid-template-areas: "left center right";
  align-items: center;
  gap: 16px; padding: 0 20px;
  background: var(--surface);
  border-bottom: 1px solid var(--border);
  position: sticky; top: 0; z-index: 20;
}
.top-left, .top-right { display: flex; align-items: center; gap: 14px; min-width: 0; }
.top-left { grid-area: left; }
.top-center { grid-area: center; display: flex; justify-content: center; min-width: 0; overflow: hidden; }
.top-right { grid-area: right; justify-content: flex-end; }
.fault-banner {
  display: flex; align-items: center; gap: 8px;
  max-width: 100%; min-width: 0;
}
.fault-banner-text {
  font-size: 0.86rem; font-weight: 700; color: var(--muted);
  white-space: nowrap; overflow: hidden; text-overflow: ellipsis;
}
.fault-banner.tone-fault .fault-banner-text { color: var(--fault); }
body:has(.fault-banner.tone-fault)::after {
  content: "";
  pointer-events: none;
  position: fixed;
  inset: 0;
  z-index: 30;
  background:
    linear-gradient(to right,
      color-mix(in srgb, var(--fault) 78%, transparent) 0,
      color-mix(in srgb, var(--fault) 42%, transparent) 22px,
      transparent 110px),
    linear-gradient(to left,
      color-mix(in srgb, var(--fault) 78%, transparent) 0,
      color-mix(in srgb, var(--fault) 42%, transparent) 22px,
      transparent 110px);
}
.brand-block { display: flex; flex-direction: column; gap: 1px; min-width: 0; }
.brand {
  margin: 0; font-size: 1.25rem; font-weight: 800;
  letter-spacing: 0.08em; white-space: nowrap;
}
.nav-clock {
  color: var(--muted); font-size: 0.72rem; font-weight: 700;
  letter-spacing: 0.04em; white-space: nowrap;
}
.top-status { display: flex; align-items: center; gap: 12px; }
.status-pill {
  padding: 6px 14px; border-radius: 999px;
  font-size: 0.85rem; font-weight: 800; letter-spacing: 0.06em;
  white-space: nowrap;
}
.status-pill.ok { background: var(--tint-ok); color: var(--accent); }
.status-pill.charge { background: var(--tint-charge); color: var(--charge); }
.status-pill.warn { background: var(--tint-warn); color: var(--warn); }
.status-pill.fault { background: var(--tint-fault); color: var(--fault); }

.bus-dots { display: flex; align-items: center; gap: 10px; }
.bus-chip {
  display: inline-flex; align-items: center; gap: 5px;
  font-size: 0.8rem; font-weight: 700; color: var(--muted);
  letter-spacing: 0.04em;
}
.dot { width: 9px; height: 9px; border-radius: 50%; display: inline-block; }
.dot.ok { background: var(--accent); }
.dot.bad { background: var(--fault); }
.dot.idle { background: var(--border-hi); }

.nav-tabs {
  display: flex; gap: 6px; padding: 4px;
  background: var(--bg); border: 1px solid var(--border); border-radius: 12px;
}
.tab {
  min-height: 38px; min-width: 78px; padding: 0 16px;
  border: 0; border-radius: 9px; background: transparent; color: var(--muted);
  font-size: 0.95rem; font-weight: 700; cursor: pointer; font-family: inherit;
}
.tab.active {
  background: var(--card); color: var(--text);
  box-shadow: 0 1px 4px rgba(0,0,0,0.2);
  outline: 1px solid var(--border-hi);
}
.desktop-form { display: inline; margin: 0; }
.btn-ghost {
  min-height: 40px; padding: 0 14px; border-radius: 10px;
  background: transparent; color: var(--muted);
  border: 1px solid var(--border); font-size: 0.9rem; font-weight: 700;
  cursor: pointer; font-family: inherit;
}
.theme-btn {
  width: 42px; height: 42px; padding: 0; border-radius: 10px;
  display: inline-flex; align-items: center; justify-content: center;
  background: var(--card); color: var(--text);
  border: 1px solid var(--border); cursor: pointer;
}
.theme-btn:hover { border-color: var(--border-hi); }

/* 1920x1200 Fullscreen Cockpit Grid */
.app-view { width: 100%; }
.cockpit {
  display: grid;
  grid-template-columns: 96px minmax(0, 47fr) minmax(0, 53fr);
  gap: 18px;
  padding: 18px 20px;
  min-height: calc(100vh - 64px);
  align-items: stretch;
}
.col-left, .col-right {
  display: flex; flex-direction: column; gap: 16px;
  min-width: 0;
}

/* Cards */
.card, .exp-card, .fix-card {
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: 20px;
}
.card { padding: 20px 22px; }
.card-label {
  color: var(--muted); font-size: 0.82rem; font-weight: 800;
  text-transform: uppercase; letter-spacing: 0.08em;
}

/* Left Power Rail (Tesla style) */
.power-rail {
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: 20px;
  padding: 14px 8px;
  display: flex;
  align-self: start;
  position: sticky;
  top: calc(64px + 18px);
  height: calc(100vh - 64px - 36px);
}
.rail-inner {
  width: 100%;
  height: 100%;
  display: flex; flex-direction: column; align-items: center;
  justify-content: space-between; gap: 8px;
}
.rail-head, .rail-foot {
  display: flex; flex-direction: column; align-items: center; gap: 2px;
}
.rail-tag {
  font-size: 0.72rem; font-weight: 800; letter-spacing: 0.08em; color: var(--muted);
}
.rail-tag.chg, .rail-lim.chg { color: var(--pwr-chg); }
.rail-lim { font-size: 0.76rem; font-weight: 700; color: var(--muted); font-variant-numeric: tabular-nums; }
.rail-track { flex: 1; width: 100%; min-height: 260px; display: flex; align-items: stretch; }
.rail-svg { width: 100%; height: 100%; display: block; }
.rail-kw {
  font-size: 1.55rem; font-weight: 800; line-height: 1.1; margin-top: 6px;
  font-variant-numeric: tabular-nums;
}
.rail-kw.chg { color: var(--pwr-chg); }
.rail-kw.warn { color: var(--warn); }
.rail-unit { font-size: 0.72rem; font-weight: 800; color: var(--muted); letter-spacing: 0.06em; }
.rail-amp { font-size: 0.8rem; font-weight: 700; color: var(--muted); font-variant-numeric: tabular-nums; }

/* Drive Cluster: Speedometer + RPM Gauge */
.drive-card { padding: 18px 22px; }
.drive-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.05fr) minmax(0, 1fr);
  gap: 16px; align-items: center;
}
.speedo-pane {
  display: flex; flex-direction: column; justify-content: space-between;
  gap: 12px; padding-right: 12px;
  border-right: 1px solid var(--border);
}
.speedo-top { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.src-pill {
  font-size: 0.74rem; font-weight: 800; letter-spacing: 0.05em;
  padding: 4px 10px; border-radius: 999px;
  background: var(--track); color: var(--muted);
}
.src-pill.ok { background: var(--tint-ok); color: var(--accent); }
.speed-hero {
  display: flex; align-items: baseline; gap: 10px;
  padding: 6px 0;
}
.speed-val {
  font-size: 6.2rem; font-weight: 800; line-height: 0.92;
  letter-spacing: -0.03em; font-variant-numeric: tabular-nums;
}
.speed-val.nodata { color: var(--muted); }
.speed-unit {
  font-size: 1.35rem; font-weight: 700; color: var(--muted);
  letter-spacing: 0.06em;
}
.speed-meta {
  display: grid; grid-template-columns: 1fr 1fr; gap: 10px;
  padding-top: 10px; border-top: 1px solid var(--border);
}
.mini-kv { display: flex; flex-direction: column; gap: 2px; }
.mini-k { font-size: 0.72rem; font-weight: 800; color: var(--muted); letter-spacing: 0.06em; }
.mini-v { font-size: 1.05rem; font-weight: 700; }
.rpm-pane { display: flex; align-items: center; justify-content: center; }
.rpm-svg { width: 100%; max-width: 280px; height: auto; display: block; }

/* SOC + Battery Icon */
.soc-card { padding: 16px 22px; }
.soc-strip {
  display: flex; align-items: center; justify-content: space-between;
  gap: 20px; flex-wrap: wrap;
}
.soc-left { display: flex; align-items: center; gap: 18px; }
.soc-num { font-size: 3.4rem; font-weight: 800; line-height: 1; letter-spacing: -0.02em; }
.batt-svg { display: block; flex-shrink: 0; }
.soc-metrics {
  display: grid; grid-template-columns: repeat(3, minmax(96px, 1fr));
  gap: 14px; flex: 1; max-width: 440px;
}

/* Native HTML <details> Expand / Collapse Cards */
.exp-card { overflow: hidden; }
.exp-sum {
  list-style: none; cursor: pointer;
  padding: 15px 20px;
  display: flex; align-items: flex-start; justify-content: space-between; gap: 12px;
}
.exp-sum::-webkit-details-marker { display: none; }
.exp-sum::after {
  content: "";
  width: 9px; height: 9px; flex-shrink: 0;
  margin-top: 6px;
  border-right: 2px solid var(--muted);
  border-bottom: 2px solid var(--muted);
  transform: rotate(45deg);
  transition: transform 140ms ease;
}
.exp-card[open] > .exp-sum::after { transform: rotate(-135deg); }
.exp-sum-inner { flex: 1; min-width: 0; }
.exp-body {
  padding: 0 20px 18px;
  border-top: 1px solid var(--border);
}
.exp-body-inner { padding-top: 14px; }
.fix-card { overflow: hidden; }
.fix-head {
  padding: 15px 20px;
  display: flex; align-items: flex-start; justify-content: space-between; gap: 12px;
}

.sum-row {
  display: flex; align-items: center; justify-content: space-between;
  gap: 10px; flex-wrap: wrap;
}
.sum-title { display: flex; align-items: center; gap: 10px; }
.sum-right { display: flex; align-items: center; gap: 10px; min-width: 0; }
.sum-meta { font-size: 0.92rem; font-weight: 700; color: var(--muted); }
.exp-card[open] .summary-pills { display: none; }
.bms-sum { display: flex; flex-direction: column; gap: 8px; }
.exp-card[open] .bms-sum-v { display: none; }

.badge {
  padding: 3px 10px; border-radius: 999px;
  font-size: 0.75rem; font-weight: 800; letter-spacing: 0.05em;
  background: var(--track); color: var(--muted);
}
.badge.tone-ok, .badge.tone-active { background: var(--tint-ok); color: var(--accent); }
.badge.tone-warn { background: var(--tint-warn); color: var(--warn); }
.badge.tone-fault { background: var(--tint-fault); color: var(--fault); }
.badge.tone-idle { background: var(--track); color: var(--muted); }

/* J1772 Charging State Diagram */
.j1772-wrap { display: flex; flex-direction: column; gap: 10px; }
.j1772-steps { display: flex; gap: 6px; flex-wrap: wrap; }
.jstep {
  flex: 1; min-width: 82px; text-align: center;
  padding: 5px 8px; border-radius: 8px;
  font-size: 0.74rem; font-weight: 800; letter-spacing: 0.05em;
  background: var(--surface); color: var(--muted);
  border: 1px solid var(--border);
}
.jstep.on { border-color: var(--border-hi); color: var(--text); }
.jstep.active { background: var(--tint-ok); border-color: var(--pwr-chg); color: var(--pwr-chg); }
.jstep.warn { background: var(--tint-warn); border-color: var(--warn); color: var(--warn); }
.jstep.fault { background: var(--tint-fault); border-color: var(--fault); color: var(--fault); }
.j1772-svg { width: 100%; height: auto; display: block; }
.j1772-callout {
  padding: 10px 14px; border-radius: 12px;
  font-size: 0.92rem; font-weight: 600; line-height: 1.35;
  background: var(--surface); color: var(--muted);
  border: 1px solid var(--border);
}
.j1772-callout.tone-active { background: var(--tint-ok); border-color: var(--pwr-chg); color: var(--text); }
.j1772-callout.tone-warn { background: var(--tint-warn); border-color: var(--warn); color: var(--text); }
.j1772-callout.tone-fault { background: var(--tint-fault); border-color: var(--fault); color: var(--text); }

/* Diagnostic Row & KV Grids */
.diag-grid {
  display: grid; grid-template-columns: 1fr 1fr; gap: 16px;
  align-items: start;
}
.diag-col {
  display: flex; flex-direction: column; gap: 16px;
  min-width: 0;
}
.kv-grid {
  display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px;
}
.kv-grid.four { grid-template-columns: repeat(4, minmax(0, 1fr)); }
.kv-grid.compact { grid-template-columns: repeat(3, minmax(0, 1fr)); margin-top: 10px; }
.kv {
  background: var(--surface); border: 1px solid var(--border);
  border-radius: 12px; padding: 10px 12px;
  display: flex; flex-direction: column; gap: 3px;
}
.kv-k { font-size: 0.72rem; font-weight: 800; color: var(--muted); letter-spacing: 0.06em; }
.kv-v { font-size: 1.12rem; font-weight: 700; }
.val-warn { color: var(--warn); }
.val-fault { color: var(--fault); }

.pill-strip { display: flex; gap: 6px; align-items: center; }
.pill-strip.wrap { flex-wrap: wrap; }
.relay-group { margin-bottom: 12px; }
.relay-group-label {
  color: var(--muted); font-size: 0.72rem; font-weight: 800;
  letter-spacing: 0.08em; margin-bottom: 6px;
}
.rpill {
  padding: 3px 8px; border-radius: 7px;
  font-size: 0.72rem; font-weight: 800; letter-spacing: 0.02em;
  background: var(--surface); color: var(--muted);
  border: 1px solid var(--border);
}
.rpill.on { background: var(--tint-ok); border-color: var(--accent); color: var(--accent); }
.pill-strip.relay-vehicle {
  display: grid; grid-template-columns: repeat(4, minmax(0, 1fr));
  align-items: start;
}
.relay-item {
  display: flex; flex-direction: column; align-items: center; gap: 3px; min-width: 0;
}
.relay-fn {
  color: var(--muted); font-size: 0.62rem; font-weight: 600;
  line-height: 1.15; text-align: center;
}
.rpill.on.fault { background: var(--tint-fault); border-color: var(--fault); color: var(--fault); }
.btn {
  min-height: 44px; padding: 10px 18px; border: 0; border-radius: 12px;
  font-size: 0.95rem; font-weight: 700; cursor: pointer; font-family: inherit;
  background: var(--track); color: var(--text);
}
.btn.sm { min-height: 38px; padding: 7px 14px; font-size: 0.88rem; }
.btn.danger { background: var(--fault); color: #ffffff; }
.note { color: var(--muted); font-size: 0.86rem; margin: 12px 0 0; }
.note.inline { margin: 0; }

/* Overhead energy-flow diagram */
.energy-card { padding: 14px 16px 10px; }
.energy-inner { display: flex; flex-direction: column; gap: 4px; }
.energy-head {
  display: flex; align-items: center; justify-content: space-between;
  gap: 10px;
}
.energy-head-r { display: flex; align-items: center; gap: 10px; }
.energy-svg { width: 100%; height: auto; display: block; max-height: 248px; }
.ef-end {
  fill: var(--muted); font-size: 10px; font-weight: 800;
  letter-spacing: 0.12em; text-anchor: middle;
}
.ef-front { text-anchor: start; }
.ef-rear { text-anchor: end; }
.ef-rail {
  fill: none; stroke: var(--track); stroke-width: 6;
  stroke-linecap: round; stroke-linejoin: round;
}
.ef-flow {
  fill: none; stroke-width: 4.5; stroke-linecap: round; stroke-linejoin: round;
  stroke-dasharray: 9 11; opacity: 0;
}
.ef-comp rect {
  fill: var(--card); stroke: var(--border-hi); stroke-width: 1.6;
}
.ef-title {
  fill: var(--text); font-size: 11px; font-weight: 800;
  text-anchor: middle; letter-spacing: 0.04em;
}
.ef-sub {
  fill: var(--muted); font-size: 9px; font-weight: 700;
  text-anchor: middle;
}
.energy-card:has(.mode-drive.flowing) .ef-flow.ef-drive,
.energy-card:has(.mode-regen.flowing) .ef-flow.ef-regen,
.energy-card:has(.mode-charge.flowing) .ef-flow.ef-ac,
.energy-card:has(.mode-charge.flowing) .ef-flow.ef-chg,
.energy-card:has(.dcdc-on.flowing) .ef-flow.ef-lv {
  opacity: 1;
  animation: ef-flow 0.7s linear infinite;
}
.energy-card:has(.mode-drive) .ef-flow.ef-drive { stroke: var(--pwr-dis); }
.energy-card:has(.mode-regen) .ef-flow.ef-regen,
.energy-card:has(.mode-charge) .ef-flow.ef-ac,
.energy-card:has(.mode-charge) .ef-flow.ef-chg { stroke: var(--pwr-chg); }
.energy-card:has(.x1-off) .ef-motor rect { stroke: var(--border); }
.energy-card:has(.x1-off) .ef-motor .ef-title,
.energy-card:has(.x1-off) .ef-motor .ef-sub { fill: var(--muted); }
.energy-card:has(.dcdc-on) .ef-flow.ef-lv { stroke: var(--warn); }
.energy-card:has(.mode-drive) .ef-motor rect,
.energy-card:has(.mode-drive) .ef-pack rect { stroke: var(--pwr-dis); }
.energy-card:has(.mode-regen) .ef-motor rect,
.energy-card:has(.mode-regen) .ef-pack rect,
.energy-card:has(.mode-charge) .ef-j1772 rect,
.energy-card:has(.mode-charge) .ef-chg-box rect,
.energy-card:has(.mode-charge) .ef-pack rect { stroke: var(--pwr-chg); }
.energy-card:has(.dcdc-on) .ef-dcdc rect,
.energy-card:has(.dcdc-on) .ef-12v rect { stroke: var(--warn); }
.energy-card:has(.moving) .ef-wheel.rear {
  animation: ef-spin 0.55s linear infinite;
  transform-box: fill-box; transform-origin: center;
}
@keyframes ef-flow { to { stroke-dashoffset: -20; } }
@keyframes ef-spin { to { transform: rotate(360deg); } }

/* 5x6 Battery Cell Array */
.cells-card { display: flex; flex-direction: column; }
.cells-inner { display: flex; flex-direction: column; }
.cells-head {
  display: flex; align-items: center; justify-content: space-between;
  gap: 12px; flex-wrap: wrap; margin-bottom: 14px;
}
.cells-head-r { display: flex; align-items: center; gap: 10px; }
.cells-summary { font-size: 1.12rem; font-weight: 700; color: var(--text); }
.cell-empty { margin-top: 16px; color: var(--warn); font-size: 1rem; font-weight: 600; }
.cell-grid {
  display: flex; flex-direction: column;
  gap: 8px;
}
.cell-row {
  display: grid;
  grid-template-columns: 44px repeat(6, minmax(0, 1fr)) 54px;
  gap: 8px; align-items: stretch;
}
.cell-mod {
  display: flex; align-items: center; justify-content: center;
  font-weight: 800; color: var(--muted); font-size: 0.95rem;
}
.cell {
  height: 4em; border-radius: 12px;
  display: flex; align-items: center; justify-content: center;
  font-size: 1.15rem; font-weight: 700; font-variant-numeric: tabular-nums;
  background: var(--cell-bg); color: var(--text);
  border: 1px solid var(--border); padding: 0;
  width: 100%; cursor: pointer; font-family: inherit;
}
.cell:hover { border-color: var(--border-hi); }
.cell.bal { background: var(--cell-bal-bg); color: var(--cell-bal-fg); border-color: var(--fault); }
.cell.lo { outline: 2.5px solid var(--warn); outline-offset: -1px; }
.cell.stale { color: var(--cell-stale-fg); background: var(--cell-stale-bg); font-weight: 500; }
.cell-delta {
  display: flex; align-items: center; justify-content: flex-end;
  font-size: 0.9rem; font-weight: 700; color: var(--muted);
}

/* Compact Floating Cell Tap Popup */
.cell-pop {
  position: fixed; z-index: 40;
  width: max-content;
}
.cell-pop[hidden] { display: none; }
.cell-pop-card {
  position: relative;
  background: var(--card); border-radius: 14px;
  padding: 12px 32px 12px 14px;
  box-shadow: var(--shadow);
  border: 1px solid var(--border-hi);
}
.cell-pop-v { font-size: 1.4rem; font-weight: 800; margin: 4px 0 6px; }
.cell-pop-line { font-size: 0.95rem; font-weight: 600; margin-top: 2px; color: var(--text); }
.cell-pop-x {
  position: absolute; top: 4px; right: 4px;
  width: 28px; height: 28px; padding: 0; border: 0;
  background: transparent; color: var(--muted);
  font-size: 1.3rem; line-height: 1; cursor: pointer;
}

/* CAN Monitor View */
.schematic-view { padding: 0; }
.schematic-pdf {
  display: block; width: 100%; height: calc(100vh - 65px);
  border: 0; background: #ffffff;
}
.can-view { padding: 18px 20px; }
.can-card { padding: 18px 22px; }
.can-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.can-sub { color: var(--muted); font-size: 0.95rem; font-weight: 600; margin-top: 4px; }
.can-btns { display: flex; gap: 8px; }
.can-btns .btn.can-btn-on { outline: 2px solid var(--accent); background: var(--surface); }
.can-dump {
  margin-top: 14px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 0.98rem; font-variant-numeric: tabular-nums;
  line-height: 1.48;
  max-height: calc(100vh - 210px);
  overflow: auto;
  user-select: text;
}
.can-line {
  display: grid;
  grid-template-columns: minmax(28ch, 42ch) 1fr;
  gap: 18px; white-space: pre;
}
.can-line.can-cols { color: var(--muted); font-size: 0.8rem; text-transform: uppercase; letter-spacing: 0.04em; }
.can-dec { color: var(--can-dec); }
.can-empty { color: var(--muted); font-size: 1.15rem; margin-top: 14px; }

/* Lost connection to the dashboard server */
body.dash-lost .top,
body.dash-lost .app-view,
body.dash-lost .cell-pop { display: none; }
body.dash-lost,
body.dash-lost *,
body.dash-lost *::before,
body.dash-lost *::after {
  animation: none !important;
  transition: none !important;
}
body.dash-lost::after { display: none; }
.conn-lost {
  position: fixed; inset: 0; z-index: 100;
  display: flex; align-items: center; justify-content: center;
  padding: 24px;
  background: var(--bg);
}
.conn-lost[hidden] { display: none; }
.conn-lost-card {
  width: min(560px, 100%);
  padding: 36px 40px;
  border-radius: 20px;
  background: var(--card);
  border: 1px solid var(--border-hi);
  box-shadow: var(--shadow);
  text-align: center;
}
.conn-lost-brand {
  font-size: 1rem; font-weight: 800; letter-spacing: 0.08em; color: var(--muted);
}
.conn-lost-title {
  margin: 14px 0 10px;
  font-size: 2.2rem; font-weight: 800; color: var(--warn);
}
.conn-lost-text { margin: 0; font-size: 1.15rem; font-weight: 600; color: var(--text); }
.conn-lost-status { margin: 18px 0 0; font-size: 1rem; font-weight: 600; color: var(--muted); }

/* Keep the fault banner readable when the navbar is too narrow for a center slot. */
@media (max-width: 1280px) {
  .top {
    grid-template-columns: minmax(0, 1fr) auto;
    grid-template-areas:
      "left right"
      "center center";
    row-gap: 8px;
    padding-top: 10px;
    padding-bottom: 10px;
  }
  .top-center:not(:has(.fault-banner)) { display: none; }
}

/* Responsive fallback for smaller dev windows */
@media (max-width: 1180px) {
  .cockpit { grid-template-columns: 76px 1fr; }
  .col-right { grid-column: 1 / -1; }
  .diag-grid { grid-template-columns: 1fr; }
}
@media (max-width: 720px) {
  .cockpit { grid-template-columns: 1fr; }
  .power-rail { display: none; }
  .drive-grid { grid-template-columns: 1fr; }
  .speedo-pane { border-right: 0; padding-right: 0; border-bottom: 1px solid var(--border); padding-bottom: 12px; }
  .kv-grid.four { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
`
