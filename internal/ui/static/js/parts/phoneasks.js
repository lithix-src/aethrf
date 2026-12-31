// What an owner's phone does when it is asked: looking again, a question to its person, and finding it when it is lost.
// The station never reaches a phone. The phone comes for its requests, so nothing here says that it knows before it does.
import { h } from '../lib/dom.js';
import { get, post, remove, replace } from '../lib/api.js';
import { hertz, when } from '../lib/format.js';
import { rootUntil } from '../lib/root.js';
import { isOwner } from '../lib/store.js';
import { ask, button, confirm, facts, toggle } from './fields.js';
import { worldMap } from './worldmap.js';

const SHOWN = 3;
const offers = { look: 'looks again', ask: 'asks its person', show: 'opens something', tell: 'shows a message', find: 'can be found' };
const whys = { screen_off: 'its screen is off', no_permission: 'a permission is missing there', sense_off: 'that sense is off there', location_off: 'its location is off', battery_saver: 'it saves battery',
  not_open: 'its app is not open', not_offered: 'its person turned that off', not_known: 'its app does not know this yet', try_later: 'its system gave no answer just then' };
const ends = { too_late: 'It did not answer in an hour. That does not mean that nothing is there', trust_ended: 'Ended, because it is not trusted any more', taken_back: 'Taken back' };
const said = { yes: 'Yes', no: 'No', unsure: 'They cannot say' };

const wanted = (r) => ({ look: () => 'A new look', ask: () => `“Do you receive ${hertz(r.ask.frequency_hz)} here?”`, show: () => 'To open something', find: () => 'Where it is' })[r.kind]();
function became(r) {
  if (r.state === 'waiting') return 'It did not fetch this yet';
  if (r.state === 'taken') return r.tap ? 'It has it, and waits for a tap there' : 'It works on it';
  if (r.state === 'done') return r.looked_at ? `It looked ${when(r.looked_at)}` : said[r.answer] || 'Done';
  if (r.state === 'refused') return 'Its person said no';
  return r.state === 'cannot' ? `Not possible: ${whys[r.reason] || 'no reason given'}` : ends[r.reason] || 'Ended';
}

// phoneAsks keeps what is known about each phone while the list is open. does carries something out and shows what went wrong.
export function phoneAsks(does) {
  const known = new Map(); // By login: requests, search, and the map with its place.
  const of = (id) => { if (!known.has(id)) known.set(id, { requests: [], search: null }); return known.get(id); };
  const base = (d) => `/v1/device-logins/${d.client_id}/requests`;
  const search = (d) => `/v1/admin/device-logins/${d.client_id}/find`;
  const offered = (d, kind) => d.said?.offers?.find((o) => o.offer === kind);

  const look = (d) => does(() => post(base(d), { kind: 'look' }));
  const question = (d) => ask(`Ask at ${d.name}`, 'Do you receive this here? Frequency in MHz', 'Ask', async (text) => {
    const hz = Math.round(Number(text.replace(',', '.')) * 1e6);
    if (!(hz > 0)) throw new Error('Give a frequency in MHz, such as 98.5.');
    await post(base(d), { kind: 'ask', ask: { question: 'receive_here', frequency_hz: hz } });
    await does(async () => {});
  });
  const trust = (d, on) => does(() => replace(`/v1/admin/device-logins/${d.client_id}/trust`, { trusted: on }));
  const see = (d) => does(async () => { of(d.client_id).search = await get(search(d)); });
  const find = (d, ring) => does(async () => { of(d.client_id).search = await replace(search(d), { ring }); });
  const begin = async (d) => {
    if (await confirm(`Look for ${d.name}?`, 'It shows that you are looking for it, and says exactly where it is once it is reached. The search waits up to 24 hours for it, and only root sees the place.', 'Look for it', 'primary')) await find(d, false);
  };
  const end = (d) => does(async () => { await remove(search(d)); forget(of(d.client_id)); of(d.client_id).search = { searching: false }; });
  function forget(one) { if (one.map) one.map.close(); one.map = null; }

  function place(d, one) {
    const at = one.search.found;
    one.map ||= worldMap({ view: null }, () => {});
    one.map.show([{ key: 'phone', kind: 'us', shape: 'us', lat: at.latitude, lon: at.longitude, name: d.name, fresh: true, reach: at.accuracy_m, label: `${d.name}, within ${Math.ceil(at.accuracy_m)} m, ${when(at.found_at, true)}` }], '');
    return [facts([['It was there', when(at.found_at)], ['Within', `${Math.ceil(at.accuracy_m)} m`], at.battery_percent !== undefined && ['Battery', `${at.battery_percent} percent`]]),
      one.search.from === 'low_battery' && h('p', { class: 'soft small' }, 'It said so by itself, because its battery was nearly empty. It may have moved since.'),
      h('div', { class: 'framed' }, one.map.el),
      h('p', { class: 'dim small' }, `The station forgets this place ${when(one.search.kept_until)} at the latest.`)];
  }

  function finding(d) {
    const one = of(d.client_id);
    const now = one.search;
    if (!offered(d, 'find')) return null;
    if (!d.trusted) return h('p', { class: 'dim small' }, 'It can be found once you trust it.');
    if (!now) return h('div', { class: 'actions' }, button('Find it', () => begin(d), { mark: 'map' }), button('Its last place', () => see(d)));
    const r = now.request;
    return h('div', { class: 'stack', 'data-testid': 'finding' },
      h('p', { role: 'status' }, h('strong', {}, now.searching ? 'Looking for it. ' : 'Nobody looks for it now. '),
        now.searching ? now.found ? `Until ${when(r.until)}.` : r.state === 'waiting' ? 'It did not answer yet. It may be off, or have no network.' : `${became(r)}.` : r?.state === 'refused' ? 'Somebody ended the search at the phone.' : now.found ? '' : 'No place is known.'),
      now.found && place(d, one),
      h('div', { class: 'actions' }, now.searching ? button('Let it ring', () => find(d, true), { mark: 'sound' }) : button('Find it', () => begin(d), { mark: 'map' }),
        (now.searching || now.found) && button(now.searching ? 'End the search' : 'Forget the place', () => end(d), { tone: 'danger' })));
  }

  return {
    // state is what the cards depend on.
    state: () => [...known].map(([id, one]) => [id, one.requests, one.search]),
    // load gets what became of the requests. A place is asked for only while root is unlocked, so that no poll asks for a finger.
    async load(list) {
      if (!isOwner()) return;
      await Promise.all(list.filter((d) => d.said?.offers?.length).map(async (d) => {
        const one = of(d.client_id);
        one.requests = (await get(base(d))).requests;
        if (one.search && rootUntil() > Date.now()) one.search = await get(search(d));
        else if (one.search?.found) { forget(one); one.search = null; } // Root is over, and so is the sight of the place.
      }));
    },
    show(d) {
      if (!d.said?.offers?.length) return null;
      const all = h('p', { class: 'small soft' }, `If asked, it ${d.said.offers.map((o) => `${offers[o.offer]}${o.offer !== 'find' && (o.how === 'tap' || !d.trusted) && o.offer !== 'tell' ? ' after a tap' : ''}`).join(', ')}.`);
      if (!isOwner()) return all;
      const list = of(d.client_id).requests.filter((r) => r.kind !== 'find').slice(0, SHOWN);
      return h('div', { class: 'stack', 'data-testid': 'asks' }, all,
        toggle('Trust it', d.trusted, (on) => trust(d, on)),
        h('p', { class: 'dim small' }, 'A trusted phone looks again without a tap and can be found, if its person allowed that there.'),
        h('div', { class: 'actions' }, offered(d, 'look') && button('Look again', () => look(d), { mark: 'search' }), offered(d, 'ask') && button('Ask its person', () => question(d))),
        list.length > 0 && h('ul', { class: 'list', 'data-testid': 'became' }, list.map((r) => h('li', {}, h('span', {}, wanted(r)), h('span', { class: 'soft small' }, `${became(r)}. Asked ${when(r.made_at)}`)))),
        finding(d));
    },
    close() { known.forEach(forget); },
  };
}
