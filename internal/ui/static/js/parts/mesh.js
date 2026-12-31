// The card “Other sources” of the map: this device as one of them, what all of them found, and their marks on the map.
import { h, region, ticking } from '../lib/dom.js';
import { get } from '../lib/api.js';
import { clock, hertz, plural, span, when } from '../lib/format.js';
import { canStayAwake, isPhone, keepAwake, leave, loadMesh, mayReport, mesh, part, say, stop, takePart, usualName } from '../lib/mesh.js';
import { isOwner, now, state } from '../lib/store.js';
import { addDevice } from './adddevice.js';
import { key } from './markers.js';
import { askedOf } from './mydevices.js';
import { alarm, badge, button, card, confirm, select, toggle } from './fields.js';

const AGAIN = 15_000;
const SHOW = 'aetherrf.mesh';
const states = { reporting: ['good', 'Reports'], quiet: ['', 'Quiet'], waiting: ['', 'Nothing yet'] };
const ways = { cellular: 'Mobile data', wifi: 'Wi-Fi', wired: 'A cable' };
const basis = { measured: 'measured', device: 'the device says so', person: 'someone said so' };
const things = { cellular: ['cell tower', 'Cell towers'], wifi: ['Wi-Fi network', 'Wi-Fi networks'], bluetooth: ['Bluetooth device', 'Bluetooth devices'] };

// inWords says what a finding is, without a guess at the reason.
export function inWords(f) {
  if (f.kind === 'signal') return `${hertz(f.frequency_hz)} ${{ found: 'comes in', nothing: 'does not come in', not_looked: 'could not be tried' }[f.state]}`;
  if (f.kind === 'connection') return f.state === 'nothing' ? 'No network' : f.state === 'not_looked' ? 'The network could not be tried' : `${ways[f.via] || 'A network'} works${f.delay_ms === undefined ? '' : `, ${f.delay_ms} ms to the station`}`;
  const [one, all] = things[f.kind];
  const more = f.technology ? ` (${f.technology.toUpperCase()})` : '';
  if (f.state !== 'found') return `${f.state === 'nothing' ? `No ${one}` : `${all} could not be looked for`}${more}`;
  return `${f.count === undefined ? all : plural(f.count, one)}${more}${f.level_dbm === undefined ? '' : `, the strongest at ${Math.round(f.level_dbm)} dBm`}`;
}

const nameOf = (id) => mesh.now?.sources.find((one) => one.id === id)?.name || id;
const showing = () => localStorage.getItem(SHOW) !== 'off';
const keyOf = (p) => `mesh ${p.latitude} ${p.longitude}`;

// marks are the places where a source found something. One without a network looks different.
export const marks = () => (showing() && mesh.now?.places ? mesh.now.places : []).map((p) => {
  const reach = p.findings.find((f) => f.finding.kind === 'connection');
  const none = reach?.finding.state === 'nothing';
  return { key: keyOf(p), kind: none ? 'mesh-none' : 'mesh', shape: 'square', lat: p.latitude, lon: p.longitude, name: none ? 'No network' : '', fresh: true,
    label: `${inWords(p.findings[0].finding)}, ${nameOf(p.findings[0].source_id)}, ${when(p.findings[0].found_at)}` };
});

// found shows what the sources found in the place that was clicked, or nothing if it was none of them.
export function found(key) {
  const p = mesh.now?.places?.find((one) => keyOf(one) === key);
  return p && [h('header', {}, h('h2', {}, 'What sources found here'), mesh.now.simulated && badge('simulated', 'Simulated')),
    h('ul', { class: 'list' }, p.findings.map((f) => h('li', {}, h('div', { class: 'stack told' }, h('strong', {}, inWords(f.finding)), h('span', { class: 'soft small' }, `${nameOf(f.source_id)}, ${when(f.found_at)}, ${basis[f.finding.basis]}`))))),
    h('p', { class: 'dim small' }, 'Somewhere in a square of about 1 km. Only the newest finding of each kind is kept.')];
}

const compared = {
  agree: () => ['good', 'The station says the same'], differ: () => ['', 'The station or another source says otherwise'],
  station_did_not_look: () => ['', 'The station has not looked'], only_station: () => ['', 'Only the station looked'],
};

// meshKey explains the squares.
export const meshKey = () => region({ class: 'map-key' }, () => [marks().map((m) => m.kind)], () => [...new Set(marks().map((m) => m.kind))].sort().map((k) => key('square', k, 'new', k === 'mesh' ? 'Something found by another source, within about 1 km' : 'No network there')));

export function otherSources(changed) {
  let [wrong, asked, closed, offered, saying] = ['', 0, false, [], ''];

  async function load() {
    asked = Date.now();
    try { await loadMesh(); wrong = ''; } catch (err) { wrong = err.message; }
    draw();
  }
  // It says whether that worked. A reason why not stays in sight, also after the list came anew.
  const does = (f) => async () => {
    let failed = '';
    try { const doing = f(); draw(); await doing; } catch (err) { failed = err.message; }
    if (!closed) { await load(); wrong = failed || wrong; draw(); }
    return !failed;
  };

  const name = h('input', { type: 'text', value: usualName(), maxlength: 40, required: true });
  const start = h('form', { class: 'stack', onsubmit: (e) => { e.preventDefault(); if (name.value.trim()) does(() => takePart(name.value.trim()))(); } },
    h('label', { class: 'field' }, h('span', {}, 'Call it'), name), h('div', { class: 'actions' }, h('button', { class: 'button primary' }, `Take part with this ${isPhone() ? 'phone' : 'computer'}`)),
    h('p', { class: 'dim small' }, 'It tells the station where it reaches it and where there is no network, to about 1 km, only while this page is in sight. You can add what you receive there. Nobody’s phone or device is identified.'));

  const mine = region({ class: 'stack', 'data-testid': 'taking-part' }, () => [part.on, part.busy, part.awake, part.waiting, part.sentAt, part.hint, part.placeless, part.asked], () => part.on && [
    h('p', { role: 'status' }, h('span', { class: 'dot busy' }), h('strong', {}, ` ${part.name} takes part. `), part.sentAt ? h('span', { class: 'soft' }, 'Last report ', ticking(() => `${span(Date.now() - part.sentAt)} ago.`)) : h('span', { class: 'soft' }, 'No report yet.')),
    part.waiting > 0 && h('p', { class: 'soft small' }, `${plural(part.waiting, 'report')} will be sent when there is a network.`),
    askedOf(part.asked) && h('p', { class: 'soft small', 'data-testid': 'asked' }, `An owner asked this device ${askedOf(part.asked)}.`),
    part.placeless && h('p', { class: 'soft small' }, part.placeless),
    part.hint && h('p', { class: 'soft small' }, part.hint),
    canStayAwake() && toggle('Keep the screen on', part.awake, (on) => { keepAwake(on).then(draw); }),
    h('div', { class: 'actions' }, button('Stop', () => { stop(); draw(); }, { mark: 'stop' }), button('Stop and delete what it reported', does(() => leave(part.id)), { tone: 'danger' })),
    h('p', { class: 'dim small' }, 'It pauses while the page is out of sight, and ends when it is closed.')]);

  // What its owner hears or sees, on a radio or television nearby.
  const wanted = h('input', { type: 'number', min: 1, max: 300000, step: 'any', placeholder: '90.3', inputmode: 'decimal' });
  const pick = h('div', {});
  const says = (received) => async () => {
    const hz = Math.round(Number(wanted.value) * 1e6);
    if (!(hz >= 1e6)) { saying = 'Choose a channel, or type a frequency in MHz.'; draw(); return; }
    const worked = await does(() => say(hz, received))();
    saying = !worked ? '' : part.waiting ? 'It is sent when there is a network.' : `Reported at ${clock(Date.now())}.`;
    draw();
  };
  const receive = h('div', { class: 'stack', 'data-testid': 'receive' }, h('h3', {}, 'What do you receive here?'), h('p', { class: 'soft small' }, 'On a radio or television where you are. The station compares it with its own antenna.'), pick,
    h('label', { class: 'field' }, h('span', {}, 'Frequency in MHz'), wanted), h('div', { class: 'actions' }, button('It comes in', says(true)), button('It does not', says(false))), region({ role: 'status', class: 'soft small' }, () => [saying], () => saying));
  get('/v1/channels', { limit: 12 }).then(({ kinds }) => {
    offered = kinds.flatMap((k) => k.channels);
    if (offered.length) pick.replaceChildren(select('A channel that arrives at the station', [['', 'Another one'], ...offered.map((c) => [String(c.frequency_hz), c.name || c.sent_name ? `${c.title}, ${c.name || c.sent_name}` : c.title])], '', (hz) => { wanted.value = hz ? Number(hz) / 1e6 : ''; }));
  }, () => {});

  const end = (one) => does(async () => { if (await confirm(`Remove ${one.name}?`, 'Everything that it reported is deleted.', 'Remove it')) await leave(one.id); });
  const list = region({ class: 'stack' }, () => [mesh.now?.sources, mesh.now?.kinds, mesh.now?.signals, part.on], () => {
    const m = mesh.now;
    if (!m) return null;
    if (!m.sources.length) return h('p', { class: 'soft', 'data-testid': 'no-sources' }, 'Only the station’s own radio takes part. A phone or another program can add what it finds where it is.');
    return [h('ul', { class: 'list near', 'data-testid': 'sources' }, m.sources.map((one) => h('li', {}, h('div', {}, h('strong', {}, one.name), h('div', { class: 'soft small' }, one.last_report_at ? ['Last report ', ticking(() => `${span(now() - Date.parse(one.last_report_at))} ago`)] : 'It has not reported yet')),
      h('div', { class: 'actions tags' }, one.simulated && badge('simulated', 'Simulated'), badge(...states[one.state]), (isOwner() || one.client_id === state.me?.client_id) && !(part.on && one.id === part.id) && button('Remove', end(one), { tone: 'small', 'aria-label': `Remove ${one.name}` }))))),
    h('ul', { class: 'list', 'data-testid': 'found-kinds' }, m.kinds.filter((k) => k.sources).map((k) => h('li', {}, h('div', { class: 'stack told' }, h('strong', {}, k.title), h('span', { class: 'soft small' }, k.summary))))),
    m.signals.length > 0 && h('ul', { class: 'list', 'data-testid': 'compared' }, m.signals.map((one) => h('li', {}, h('div', { class: 'stack told' }, h('a', { href: `#/history?hz=${one.frequency_hz}` }, one.title),
      h('span', { class: 'soft small' }, one.sources.map((x) => `${nameOf(x.source_id)}: ${{ found: 'comes in', nothing: 'does not come in', not_looked: 'could not try' }[x.state]}`).join('. '), '.'), h('div', {}, badge(...compared[one.comparison]())))))),
    h('p', { class: 'dim small' }, 'From the last 7 days. These are reports, and no records of this station. A difference says nothing about the reason, because each is in another place.')];
  });
  const shown = region({}, () => [Boolean(mesh.now?.places?.length)], () => mesh.now?.places?.length > 0 && toggle('Show them on the map', showing(), (on) => { localStorage.setItem(SHOW, on ? 'on' : 'off'); shownAgain(); }));
  const shownAgain = () => { shown.querySelector('[role="switch"]')?.setAttribute('aria-checked', String(showing())); changed(); };
  const trouble = region({}, () => [part.problem, wrong], () => (part.problem || wrong) && alarm(part.problem || wrong));

  const added = isOwner() && addDevice();

  const parts = [mine, list, shown, trouble];
  function draw() {
    if (closed) return;
    parts.forEach((r) => r.update());
    receive.lastChild.update();
    start.hidden = part.on || !mayReport();
    start.querySelector('button').disabled = part.busy;
    receive.hidden = !part.on;
    changed();
  }
  load();
  return {
    el: card({ is: ['heard', 'Mesh'], 'data-testid': 'mesh' }, h('h2', {}, 'Other sources'), mine, start, receive, trouble, list, shown, added && added.el),
    update() { parts.forEach((r) => r.update()); if (Date.now() - asked > AGAIN) load(); },
    close() { closed = true; added?.close?.(); },
  };
}
