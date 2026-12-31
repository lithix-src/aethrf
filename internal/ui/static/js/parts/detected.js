// What phones and other sources found that is no channel, below the lists of what can be played. They have no way to
// play anything, and the page says so. Their channels are in the lists, with their names.
import { h, region } from '../lib/dom.js';
import { when } from '../lib/format.js';
import { loadMesh, mesh } from '../lib/mesh.js';
import { block, badge, link } from './fields.js';
import { inWords } from './mesh.js';

const AGAIN = 30_000;

// newest has the last finding of each kind of each source, without connections, which are about the network.
function newest() {
  const by = new Map();
  for (const f of (mesh.now?.places || []).flatMap((p) => p.findings).sort((a, b) => Date.parse(b.found_at) - Date.parse(a.found_at))) {
    const key = [f.finding.kind, f.finding.technology].join();
    const had = by.get(f.source_id) || new Map();
    if (['connection', 'signal'].includes(f.finding.kind) || had.has(key)) continue;
    by.set(f.source_id, had.set(key, f));
  }
  return by;
}

export function detected() {
  let asked = 0;
  const load = () => { asked = Date.now(); return loadMesh().then(() => draw.update(), () => {}); };
  const draw = region({ ...block('heard', 'Your devices'), class: 'card', 'data-testid': 'detected' }, () => [mesh.now?.sources, mesh.now?.kinds, mesh.now?.places?.length], () => {
    const m = mesh.now;
    if (!m?.sources.length) return null;
    const by = newest();
    // Without the permission to see places there are only the counts of all sources together.
    const others = !m.places && m.kinds.filter((k) => k.sources && !['connection', 'signal'].includes(k.kind));
    return [h('h2', {}, 'What your devices detect'),
      h('p', { class: 'soft' }, 'Channels that came in where they are stand in the lists above, with their names. A phone has no receiver for television or radio, so its person says which come in. Only the station’s own radio plays them here.'),
      h('ul', { class: 'list' }, m.sources.map((one) => h('li', {}, h('div', { class: 'stack told' }, h('strong', {}, one.name), one.simulated && badge('simulated', 'Simulated'),
        [...(by.get(one.id)?.values() || [])].map((f) => h('span', { class: 'soft small' }, `${inWords(f.finding)}, ${when(f.found_at)}`)),
        !by.has(one.id) && m.places && h('span', { class: 'soft small' }, one.last_report_at ? 'It has counted no cell towers, networks or devices.' : 'It has not reported yet.')))),
      others && others.map((k) => h('li', {}, h('div', { class: 'stack told' }, h('strong', {}, k.title), h('span', { class: 'soft small' }, k.summary))))),
      h('p', { class: 'dim small' }, 'Cell towers, Wi-Fi and Bluetooth are only counted. They are private, so nothing of them can be played or read.'),
      h('div', { class: 'actions' }, link('#/map', 'Say what comes in where you are', 'small', 'map'))];
  });
  const redraw = draw.update;
  const see = () => { redraw(); draw.hidden = !mesh.now?.sources.length; }; // An empty card would say nothing.
  draw.update = () => { see(); if (Date.now() - asked > AGAIN) load(); };
  see();
  load();
  return draw;
}
