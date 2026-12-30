// The first card of a record: what it is, in plain words, and what can be done with it.
// Nothing here uses the receiver, except the buttons that say so.
import { h } from '../lib/dom.js';
import { channel, outputOf, soundOf, tvChannel, typeTitle } from '../lib/bands.js';
import { db, megahertz } from '../lib/format.js';
import { alerts } from './alerts.js';
import { badge, button, card, link, note } from './fields.js';
import { listenButton, listenNote, listenNow } from './golive.js';
import { messages, tag } from './messages.js';
import { gallery } from './pictures.js';
import { player } from './player.js';
import { programs, videoPlayer, watchButton, watchNote } from './screen.js';
import { stationText } from './stationtext.js';

const MOST = 8;
const sure = { band_plan: 'Likely, from the frequency alone', received: 'Recognized while listening', decoded: 'Read from its messages', receiver: 'Probably made by the receiver itself, and nothing on the air' };

function offer(o) {
  const to = o.playback.listen_to || [];
  if (o.playback.available || !to.length) return null;
  return h('div', { class: 'stack', 'data-testid': 'offer' }, h('p', { class: 'soft' }, 'These stations were on the air. Listening uses the receiver now, and makes a new record.'),
    h('div', { class: 'actions' }, to.slice(0, MOST).map((hz, i) => listenButton(hz, undefined, i ? '' : 'primary'))), listenNote());
}

function watch(o) {
  const to = o.playback.watch || [];
  if (o.playback.available || !to.length) return null;
  return h('div', { class: 'stack', 'data-testid': 'offer-watch' }, h('p', { class: 'soft' }, 'These television channels were on the air. Watching uses the receiver now, and makes a new record.'),
    h('div', { class: 'actions' }, to.map((hz, i) => watchButton(hz, undefined, i ? '' : 'primary'))), watchNote());
}

function signals(o) {
  const list = [...(o.signals || [])].sort((a, b) => b.above_noise_db - a.above_noise_db);
  if (!list.length) return null;
  const body = h('tbody', {});
  const fill = (n) => body.replaceChildren(...list.slice(0, n).map((s) => h('tr', { 'data-type': s.type }, h('td', { class: 'mono' }, `${megahertz(s.frequency_hz, 5e4)} MHz`),
    h('td', {}, h('strong', {}, s.title), h('div', { class: 'dim small' }, s.basis === 'receiver' ? `${sure.receiver}.` : `${sure[s.basis]}. ${outputOf(s.type)}`)), h('td', { class: 'mono' }, `${db(s.above_noise_db)} above noise`),
    h('td', { class: 'sound' }, channel(s.frequency_hz) ? listenNow(s.frequency_hz) : tvChannel(s.frequency_hz) ? watchButton(s.frequency_hz, 'Watch now', 'small') : h('span', { class: 'dim small' }, soundOf(s.type))))));
  fill(MOST);
  const all = list.length > MOST && button(`Show all ${list.length}`, () => { fill(list.length); all.remove(); });
  return h('details', { open: true, 'data-testid': 'signal-list' }, h('summary', {}, `Signals in it: ${list.length}`), h('div', { class: 'scroll' }, h('table', { class: 'blocks' }, body)), all);
}

export function contents(o, read) {
  const types = [...new Set((o.signals || []).map((s) => s.type))];
  return card({ is: ['know', 'In short'], 'data-testid': 'contents' }, h('header', {}, h('h2', {}, 'What this is'), h('div', { class: 'actions tags' }, read && tag(o.decoded.kind, o.decoded.groups), o.holds.includes('video') && badge('good', 'Video'), o.holds.includes('audio') && badge('good', 'Sound'), o.holds.includes('pictures') && badge('good', 'Pictures'), o.holds.includes('station_text') && badge('data', 'Station text'), o.holds.includes('alerts') && badge('warn', 'Warnings or tests'), o.holds.includes('spectrum') && badge('data', 'Signal strength'), types.slice(0, 3).map((t) => badge('', typeTitle(t))))),
    h('p', { 'data-testid': 'description' }, o.description),
    read?.some((one) => one.latitude !== undefined) && h('div', {}, link(`#/map?record=${o.id}`, 'Show on the map', '', 'map')),
    read && messages(o.decoded.kind, read),
    (o.videos || []).map((v) => videoPlayer(v, o)),
    programs(o.television),
    gallery(o.pictures),
    stationText(o.station_text),
    alerts(o.alerts),
    (o.recordings || []).map((r) => player(r, o)),
    !o.playback.available && !o.pictures && note(o.television ? 'No video in this record' : 'No sound in this record', o.playback.detail), offer(o), watch(o), signals(o));
}
