// Every stored observation, newest first: what each one is, and what can be done with it.
import { h, narrow, swap } from '../lib/dom.js';
import { extent, plural, when, zone } from '../lib/format.js';
import { get } from '../lib/api.js';
import { typeTitle } from '../lib/bands.js';
import { who } from '../lib/people.js';
import { radioName, several } from '../lib/radios.js';
import { profile, simulated, state } from '../lib/store.js';
import { alarm, badge, button, card, labelled, link, page, select } from '../parts/fields.js';
import { listenNow } from '../parts/golive.js';
import { toReview } from '../parts/highlights.js';
import { counted, kinds as read, messages, senders, tag } from '../parts/messages.js';
import { videoPlayer } from '../parts/screen.js';
import { player } from '../parts/player.js';

const PAGE = () => (narrow() ? 12 : 25);
const columns = () => [`Time (${zone()})`, 'What it is', 'Signals seen', 'Requested by', 'You can'];

// origin finds out who asked for an observation. A caller who may not see the job gets null.
export async function origin(o) {
  if (o.duty_id) return { name: 'Standing duty', detail: o.duty_id, kind: 'duty' };
  try { return who(await get(`/v1/jobs/${o.job_id}`)); } catch { return null; }
}

// kinds counts the signals of a record by what they probably are, most common first.
export function kinds(o) {
  const count = {};
  for (const s of o.signals || []) {
    const type = s.basis === 'receiver' ? 'receiver' : s.type;
    count[type] = (count[type] || 0) + 1;
  }
  return Object.entries(count).sort((a, b) => b[1] - a[1]);
}

export async function render({ query, go }) {
  const filter = { recipe: query.get('recipe') || '', type: query.get('type') || '', holds: query.get('holds') || '', find: query.get('find') || '', radio: query.get('radio') || '' };
  const kind = state.finds.find((e) => e.id === filter.find);
  const to = (change) => go(`/records?${new URLSearchParams(Object.entries({ ...filter, ...change }).filter(([, v]) => v))}`);
  const rows = h('tbody', {});
  const problem = h('div', {});
  const older = button('Show older', () => more());
  let token;
  let newest = null; // Of one kind of message, if that is what someone chose.

  async function more() {
    older.disabled = true;
    try {
      const found = await get('/v1/observations', { profile_id: filter.recipe, signal_type: filter.type, receiver_id: filter.radio, holds: filter.holds, signal_from_hz: kind?.from_hz, signal_to_hz: kind?.to_hz, limit: PAGE(), page_token: token });
      const by = await Promise.all(found.observations.map(origin));
      token = found.next_page_token;
      if (!rows.children.length && read[filter.holds] && found.observations[0]) newest = { o: found.observations[0], list: await senders(found.observations[0]) };
      rows.append(...labelled(columns(), found.observations.map((o, i) => row(o, by[i], go))));
      older.hidden = !token;
    } catch (err) {
      swap(problem, alarm(err.message));
    }
    older.disabled = false;
  }
  await more();
  const any = filter.recipe || filter.type || filter.holds || filter.find || filter.radio;
  const table = rows.children.length ? h('div', { class: 'scroll' }, h('table', { class: 'blocks records' }, h('thead', {}, h('tr', { class: 'label' }, columns().map((t) => h('th', {}, t)))), rows))
    : h('p', { class: 'soft' }, any ? 'No stored observation fits this choice.' : 'No observation is stored yet. The first sweep will appear here.');
  return {
    el: h('div', {}, page('Records / evidence', 'Stored observations', link('#/history', 'History', '', 'history')),
      newest && card({ is: 'heard', 'data-testid': 'newest' }, h('header', {}, h('h2', {}, `${read[filter.holds].title}: the newest reading`), link(`#/record/${newest.o.id}`, 'Open the record', '', 'records')), messages(filter.holds, newest.list)),
      !any && toReview(),
      card({ is: ['station', 'What is kept'], class: newest || !any ? 'after' : '' }, h('div', { class: 'filters', 'data-testid': 'filters' },
        select('Known kind', [['', 'Any kind'], ...state.finds.map((e) => [e.id, e.title]).sort((a, b) => a[1].localeCompare(b[1]))], filter.find, (find) => to({ find })),
        select('Type of signal', [['', 'Any type'], ...state.plan.types.map((t) => [t.type, t.title])], filter.type, (type) => to({ type })),
        select('Contents', [['', 'Anything'], ['audio', 'Sound you can play'], ['video', 'Television you can watch'], ...Object.entries(read).map(([id, k]) => [id, `${k.title} that were read`]), ['pictures', 'Pictures from space'], ['station_text', 'Text from an FM station'], ['alerts', 'Warnings and tests of weather radio'], ['spectrum', 'A spectrum']], filter.holds, (holds) => to({ holds })),
        state.profiles.length > 1 && select('Recipe', [['', 'All recipes'], ...state.profiles.map((p) => [p.id, p.title || p.id])], filter.recipe, (recipe) => to({ recipe })),
        several() && select('Radio', [['', 'All radios'], ...state.radios.map((r) => [r.id, r.name])], filter.radio, (radio) => to({ radio }))),
      h('p', { class: 'dim small' }, 'A type is what a signal probably is, from its frequency. Reading and playing a record never use the receiver. “Listen now” does: it plays the strongest station of a scan as it is at this moment.'), table, problem, h('div', { class: 'actions' }, older))),
    close: () => player.release(),
  };
}

function row(o, by, go) {
  const name = o.profile.title || profile(o.profile.id)?.title || o.profile.id;
  const heard = (o.recordings || []).find((r) => r.state === 'available');
  const video = (o.videos || []).find((v) => v.state === 'available');
  const now = o.playback?.listen_to?.[0];
  const seen = kinds(o);
  const stop = (event) => event.stopPropagation();
  return h('tr', { class: 'go', 'data-testid': 'record', onclick: () => go(`/record/${o.id}`) },
    h('td', { class: 'mono' }, when(o.started_at, true)),
    h('td', {}, h('a', { href: `#/record/${o.id}` }, `${name} · ${extent(o.profile)}`), h('div', { class: 'soft small' }, what(o)), h('div', { class: 'actions tags' }, (several() || o.receiver_id !== 'main') && badge('', radioName(o.receiver_id)), o.decoded && tag(o.decoded.kind, o.decoded.groups), o.capture === 'live' && badge('data', 'Live'), o.config_source === 'manual_override' && badge('warn', 'Manual override'), by?.kind === 'agent' && badge('agent', 'Agent'), simulated() && badge('simulated', 'Simulated'))),
    h('td', {}, h('div', { class: 'tags actions' }, !o.signals ? h('span', { class: 'dim small' }, 'Not examined') : seen.length ? seen.slice(0, 3).map(([type, n]) => badge('', `${n} × ${type === 'receiver' ? 'Made by the receiver' : typeTitle(type)}`)) : h('span', { class: 'dim small' }, 'Nothing stands out'))),
    h('td', { class: 'soft' }, by ? `${by.name}${by.detail ? ` · ${by.detail}` : ''}` : 'Another caller'),
    h('td', { onclick: (heard || video) && stop }, video ? videoPlayer(video, o) : heard ? player(heard, o) : now ? h('div', { onclick: stop }, listenNow(now)) : h('span', { class: 'soft small' }, o.decoded?.count ? `See the ${read[o.decoded.kind].many}` : o.pictures?.length ? h('strong', {}, 'See its pictures') : o.holds.includes('spectrum') ? 'See its spectrum' : 'Read its summary')));
}

// what says in a few words what a record holds.
function what(o) {
  const sound = o.recordings || [];
  if (o.decoded) return `${counted(o.decoded.kind, o.decoded.count, o.decoded.groups)}, from ${plural(o.decoded.messages, 'message')}`;
  if (sound.some((r) => r.state === 'available')) return `Sound of ${Math.round(sound.reduce((sum, r) => sum + r.seconds, 0))} s, and signal strength${o.station_text?.name ? `. The station says “${o.station_text.name}”` : ''}`;
  if (o.television) return (o.videos || []).some((v) => v.state === 'available') ? 'Television, and signal strength' : o.videos?.length ? 'Signal strength. Its video was removed' : 'Television channel. No video was recorded';
  if (o.pictures) return o.pictures.length ? `${plural(o.pictures.length, 'picture')} from the space station` : 'Looked for pictures from space. None came';
  if (sound.length) return 'Signal strength. Its sound was removed';
  return o.holds.includes('spectrum') ? 'Signal strength only, no sound' : 'Summary only. Its spectrum was removed';
}
