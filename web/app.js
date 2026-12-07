'use strict';
// Bunny Save Sync control page. Same look and helpers as Bunny Save; DOM is built with h() (never innerHTML)
// because setup and file names come from the server.
const $ = (s, r = document) => r.querySelector(s);
const NS = 'http://www.w3.org/2000/svg';
const P = { // 24x24 stroke icons, same set as Bunny Save
  check: 'M20 6 9 17l-5-5', chev: 'm9 18 6-6-6-6', alert: 'M12 3l10 18H2zM12 10v5M12 18h.01',
  info: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM12 11v5M12 8h.01', save: 'M5 3h11l3 3v15H5zM8 3v5h7V3M8 21v-7h8v7',
  folder: 'M3 6a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z',
  server: 'M3 4h18v6H3zM3 14h18v6H3zM7 7h.01M7 17h.01', sliders: 'M4 7h9M17 7h3M4 17h3M11 17h9M15 5v4M9 15v4',
  sync: 'M21 12a9 9 0 1 1-3-6.7L21 8M21 3v5h-5', power: 'M12 3v9M6.3 6.3a8 8 0 1 0 11.4 0',
  archive: 'M3 4h18v4H3zM5 8v12h14V8M10 12h4', term: 'M4 5h16v14H4zM8 10l3 2-3 2M13 15h4', plug: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM8 12l3 3 5-6',
};
function ico(n) {
  const s = document.createElementNS(NS, 'svg'); s.setAttribute('viewBox', '0 0 24 24'); s.setAttribute('class', 'i'); s.setAttribute('aria-hidden', 'true');
  const p = document.createElementNS(NS, 'path'); p.setAttribute('d', P[n] || P.info); s.append(p); return s;
}
function h(tag, attrs = {}, ...kids) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (v == null || v === false) continue;
    if (k === 'class') e.className = v;
    else if (k.startsWith('on')) e.addEventListener(k.slice(2), v);
    else if (k === 'value') e.value = v;
    else if (k === 'checked') e.checked = !!v;
    else e.setAttribute(k, v === true ? '' : v);
  }
  for (const k of kids.flat()) if (k != null && k !== false) e.append(k.nodeType ? k : document.createTextNode(k));
  return e;
}
const api = async (method, url, body) => {
  // X-Bunny-Sync is required on writes: it keeps other websites from driving this local API
  const r = await fetch(url, { method, headers: { 'Content-Type': 'application/json', 'X-Bunny-Sync': '1' }, body: body ? JSON.stringify(body) : undefined });
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(j.error || r.statusText);
  return j;
};
const fmtSize = n => { if (n == null) return ''; const u = ['B', 'KB', 'MB', 'GB', 'TB']; let i = 0; while (n >= 1024 && i < 4) { n /= 1024; i++; } return n.toFixed(i ? 1 : 0) + ' ' + u[i]; };
const fmtTime = s => s ? new Date(s).toLocaleString() : 'never';
const NOAUTO = { autocomplete: 'off', autocapitalize: 'off', autocorrect: 'off', spellcheck: 'false' };
const btn = (icon, label, o = {}) => h('button', { type: 'button', class: 'btn ' + (o.cls || ''), onclick: o.onclick, title: o.title }, icon ? ico(icon) : null, label ? h('span', {}, label) : null);
const ib = (icon, title, onclick) => h('button', { type: 'button', class: 'ib', title, 'aria-label': title, onclick }, ico(icon));
function toast(msg, kind = '', ms = 3500) {
  const t = h('div', { class: 'toast ' + kind }, ico(kind === 'err' ? 'alert' : kind === 'ok' ? 'check' : 'info'), h('span', {}, msg)); $('#toasts').append(t); setTimeout(() => t.remove(), ms);
}
// replaceChildren with h()'s rules: nested arrays flattened, null/false skipped
const fill = (el, ...kids) => el.replaceChildren(...kids.flat(2).filter(k => k != null && k !== false));
const run = async (b, fn) => { b.classList.add('busy'); try { await fn(); } catch (e) { toast(e.message, 'err', 6000); } finally { b.classList.remove('busy'); } };

// ------------------------------------------------------------ status (redrawn on every poll)
function drawStatus(s) {
  const c = s.config, p = s.progress;
  const pill = !c.server ? h('span', { class: 'pill' }, 'Not set up')
    : s.running ? h('span', { class: 'pill ok' }, h('span', { class: 'spin' }), 'Syncing')
    : s.last_error ? h('span', { class: 'pill bad' }, 'Last check failed') : h('span', { class: 'pill ok' }, 'Up to date');
  fill($('#status'),
    h('h3', { id: 'h-status' }, ico('sync'), 'Status', h('span', { class: 'grow' }), pill),
    h('div', { class: 'kv' },
      h('span', {}, 'Server: ', h('span', { class: 'mono' }, c.server || 'not set')),
      h('span', {}, 'Last success: ' + fmtTime(s.last_ok)),
      h('span', {}, 'Next check: ' + (s.running ? 'running now' : fmtTime(s.next_run)))),
    p ? [h('div', { class: 'bar', role: 'progressbar', 'aria-valuemin': 0, 'aria-valuemax': p.total, 'aria-valuenow': p.done },
      h('i', { style: `width:${p.total ? (100 * p.done / p.total).toFixed(1) : 0}%` })),
      h('div', { class: 'small muted' }, `${p.file}: ${fmtSize(p.done)} of ${fmtSize(p.total)}`)] : null);
  const al = $('#alert'); al.hidden = !s.last_error; al.textContent = s.last_error ? 'Last check failed: ' + s.last_error : '';
}

function drawLocal(s) {
  const body = s.local.length ? s.local.map(f => [h('div', { class: 'fh' }, ico('folder'), f.name),
    h('div', { class: 'list' }, f.files.map(x => h('div', { class: 'lrow' }, h('span', { class: 'nm mono', title: x.name }, x.name),
      h('span', { class: 'muted' }, fmtSize(x.size)), h('span', { class: 'muted dt' }, fmtTime(x.modified)))))])
    : h('p', { class: 'hint' }, ico('info'), 'No backups downloaded yet.');
  fill($('#local'),h('h3', { id: 'h-local' }, ico('archive'), 'Backups on this PC'),
    h('p', { class: 'small muted' }, s.config.dest), body);
}

let logPre = null;
function drawLog(s) {
  if (!logPre) {
    logPre = h('pre', { class: 'mono' });
    $('#log').append(h('details', { class: 'sec' }, h('summary', {}, ico('term'), 'Log', h('span', { class: 'sum' }), h('span', { class: 'chev' }, ico('chev'))), h('div', { class: 'body' }, logPre)));
  }
  const t = s.log.slice().reverse().join('\n') || 'Nothing yet.';
  if (logPre.textContent !== t) logPre.textContent = t;
}

// ------------------------------------------------------------ settings (built once, so polling never clobbers typing)
function drawSettings(c) {
  const f = {
    server: h('input', { ...NOAUTO, id: 'f-server', class: 'mono', value: c.server, placeholder: 'http://127.0.0.1:8484' }),
    dest: h('input', { ...NOAUTO, id: 'f-dest', class: 'mono', value: c.dest }),
    keep: h('input', { id: 'f-keep', type: 'number', min: 1, max: 1000, value: c.keep }),
    interval: h('input', { id: 'f-interval', type: 'number', min: 5, max: 1440, value: c.interval_minutes }),
    autostart: h('input', { type: 'checkbox', checked: c.autostart }),
    all: h('input', { type: 'checkbox', checked: c.all_setups }),
  };
  const picked = new Set(c.setups || []);
  let known = [];
  const list = h('div', { class: 'setups' }), conn = h('p', { class: 'hint' });
  const drawSetups = () => {
    const missing = [...picked].filter(id => !known.some(s => s.id === id)).map(id => ({ id, name: id + ' (not on server)' }));
    list.replaceChildren(...[...known, ...missing].map(s => {
      const cb = h('input', { type: 'checkbox', checked: f.all.checked || picked.has(s.id), disabled: f.all.checked,
        onchange: () => cb.checked ? picked.add(s.id) : picked.delete(s.id) });
      return h('label', { class: 'chk' }, cb, s.name);
    }));
  };
  f.all.addEventListener('change', drawSetups);
  const load = async () => {
    if (!f.server.value.trim()) { conn.replaceChildren(ico('info'), 'Enter the address of your Bunny Save server.'); return; }
    try {
      const r = await api('GET', '/api/setups?server=' + encodeURIComponent(f.server.value.trim()));
      known = r.setups || []; conn.className = 'hint ok';
      conn.replaceChildren(ico('plug'), `Connected to ${r.info.hostname || 'server'}, Bunny Save ${r.info.version || ''}, ${known.length} setup(s).`);
    } catch (e) { conn.className = 'hint bad'; conn.replaceChildren(ico('alert'), e.message); }
    drawSetups();
  };
  const testBtn = btn('plug', 'Connect', { onclick: () => run(testBtn, load) });
  const saveBtn = btn('save', 'Save', { cls: 'primary', onclick: () => run(saveBtn, async () => {
    await api('PUT', '/api/config', { server: f.server.value, dest: f.dest.value, keep: +f.keep.value, interval_minutes: +f.interval.value,
      autostart: f.autostart.checked, all_setups: f.all.checked, setups: [...picked] });
    toast('Saved. Checking the server now.', 'ok'); refresh();
  }) });
  f.server.addEventListener('keydown', e => { if (e.key === 'Enter') testBtn.click(); });
  fill($('#settings'),
    h('h3', { id: 'h-settings' }, ico('sliders'), 'Settings'),
    h('label', { for: 'f-server' }, 'Bunny Save server', h('div', { class: 'row' }, h('div', { class: 'grow' }, f.server), testBtn)),
    conn,
    h('label', { for: 'f-dest' }, 'Download folder', f.dest),
    h('div', { class: 'grid' },
      h('label', { for: 'f-keep' }, 'Keep last backups per setup', f.keep),
      h('label', { for: 'f-interval' }, 'Check every (minutes)', f.interval)),
    h('label', { class: 'chk' }, f.autostart, 'Start at login (catches up on backups made while this PC was off)'),
    h('label', { class: 'chk' }, f.all, 'All setups, including ones added later'),
    list,
    h('div', { class: 'row' }, h('span', { class: 'grow' }), saveBtn));
  load();
}

// ------------------------------------------------------------ main
let first = true, timer = null;
async function refresh() {
  clearTimeout(timer);
  let s = null;
  try { s = await api('GET', '/api/state'); } catch (e) {
    $('#alert').hidden = false; $('#alert').textContent = 'Bunny Save Sync is not running. Start it again to use this page.';
  }
  if (s) {
    if (first) { first = false; $('#ver').textContent = s.version; drawSettings(s.config); }
    drawStatus(s); drawLocal(s); drawLog(s);
  }
  timer = setTimeout(refresh, s && s.running ? 1500 : 5000);
}
const syncBtn = btn('sync', 'Sync now', { cls: 'primary', onclick: () => run(syncBtn, async () => { await api('POST', '/api/sync'); setTimeout(refresh, 400); }) });
$('#actions').append(syncBtn,
  ib('folder', 'Open download folder', () => api('POST', '/api/open-folder').catch(e => toast(e.message, 'err'))),
  ib('power', 'Quit Bunny Save Sync (starts again at next login)', () => api('POST', '/api/quit').then(() => toast('Stopped.', 'ok')).catch(e => toast(e.message, 'err'))));
refresh();
