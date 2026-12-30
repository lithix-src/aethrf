// The owner's other stations: a field in the frame to choose which one the page shows, a line
// that says so, and the page in Settings where an owner adds them.
import { h, region, swap, ticking } from '../lib/dom.js';
import { away, remove, replace, there, visit } from '../lib/api.js';
import { span, when } from '../lib/format.js';
import { isOwner, now, refresh, state } from '../lib/store.js';
import { alarm, badge, button, card, confirm, facts, note } from './fields.js';

const go = (o, hash) => visit({ id: o.id, name: o.name, home: away()?.home || state.station.station_id }, hash);
export { go as lookAt };

// chooser is the name of the station, and a choice of them once there are others.
export const chooser = () => region({ class: 'which' }, () => state.others.map((o) => [o.id, o.name]), () => {
  if (!state.others.length) return h('span', { class: 'station-name' }, state.station.station_id);
  const mine = away()?.home || state.station.station_id;
  return h('select', { class: 'station-name', 'aria-label': 'Station', onchange: (e) => { const to = state.others.find((o) => o.id === e.target.value); if (to) go(to); else visit(null); } },
    h('option', { value: '' }, mine), state.others.map((o) => h('option', { value: o.id, selected: o.id === away()?.id }, o.name)));
});

export const banner = () => away() && h('div', { class: 'banner away', 'data-testid': 'away' },
  h('span', {}, 'You are looking at ', h('strong', {}, away().name), ', another station. From here you can read it, and start or change nothing.'),
  button(`Back to ${away().home}`, () => visit(null)));

const titles = {
  not_reached: 'Not reached', not_private: 'Not in a private network', other_certificate: 'Another certificate', login_refused: 'Login refused',
  login_may_do_more: 'This login may do too much', other_mode: 'One is simulated, one is not', itself: 'This is the same station', not_understood: 'No understandable answer',
};
const stateOf = (o) => (o.state === 'reached' ? badge('good', 'Answered') : o.state === 'failed' ? badge('warn', titles[o.reason] || 'Failed') : badge('', 'Not asked yet'));

// slug makes the name in paths, which stays when somebody renames the station.
function slug(name) {
  const base = name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^[^a-z]+|-+$/g, '').slice(0, 40) || 'station';
  return state.others.some((o) => o.id === base) ? `${base}-${Date.now().toString(36).slice(-4)}` : base;
}

// form adds a station, or changes `o`. save returns whether it worked.
function form(save, o) {
  const text = (props) => h('input', { type: 'text', required: true, autocomplete: 'off', autocapitalize: 'off', spellcheck: 'false', ...props });
  const name = text({ maxlength: 60, placeholder: 'Cabin', value: o?.name });
  const address = text({ maxlength: 250, placeholder: '192.168.1.30:8443', value: o?.address });
  const print = text({ maxlength: 128, value: o?.fingerprint });
  const login = text({ type: 'password', autocomplete: 'new-password', maxlength: 200, required: !o });
  const field = (label, input, hint) => h('label', { class: 'field' }, h('span', {}, label), input, hint && h('span', { class: 'dim small' }, hint));
  const send = h('button', { class: 'button primary' }, o ? 'Save' : 'Add this station');
  const submit = async (event) => {
    event.preventDefault();
    if (!name.value.trim()) return;
    const its = event.target;
    send.disabled = true;
    const done = await save(o?.id || slug(name.value.trim()), { name: name.value.trim(), address: address.value.trim(), fingerprint: print.value.trim(), ...(login.value && { login: login.value.trim() }) });
    send.disabled = false;
    if (done && !o) its.reset();
  };
  return h('form', { class: 'stack', onsubmit: submit }, field('Name', name), field('Its address and port', address, 'Settings, Phone of that station shows it, without https://.'),
    field('Fingerprint of its certificate', print, 'From the same place. So nobody else can pretend to be it.'), field('Its login', login, o ? 'Leave this empty to keep the login that it has.' : 'Made there under Settings, Access & agents, for a program, with the level “read”.'), h('div', {}, send));
}

export function stationsPage() {
  if (away()) {
    return { el: h('div', { class: 'stack' }, note('This is another station', `${away().home} has the list of your stations.`), h('div', {}, button(`Back to ${away().home}`, () => visit(null, '#/settings/stations')))), update() {} };
  }
  const problem = h('div', {});
  const act = async (what) => {
    swap(problem);
    let done = true;
    try { await what(); } catch (err) { done = false; swap(problem, alarm(err.message)); }
    try { await refresh(); } catch (err) { swap(problem, alarm(err.message)); }
    list.update();
    return done;
  };
  const save = (id, body) => act(() => replace(`/v1/admin/stations/${id}`, body));
  const drop = (o) => async () => {
    if (await confirm('Forget this station?', `This station forgets “${o.name}” and its login. Nothing changes there: revoke the login there too.`, 'Forget it')) act(() => remove(`/v1/admin/stations/${o.id}`));
  };
  const one = (o) => card({ 'data-testid': 'one-station', 'data-id': o.id }, h('header', {}, h('h3', {}, o.name), stateOf(o)),
    facts([o.station_id && ['Calls itself', o.station_id], o.version && ['Version', o.version], o.address && ['Address', h('span', { class: 'mono' }, o.address)],
      o.answered_at && ['Last answer', ticking(() => { const at = state.others.find((x) => x.id === o.id)?.answered_at || o.answered_at; return `${span(Math.max(0, now() - Date.parse(at)))} ago`; })], ['Added', when(o.added_at)]]),
    o.state === 'failed' && note(titles[o.reason] || 'Failed', o.detail, 'warn', 'warn'),
    h('div', { class: 'actions' }, button('Look at it', () => go(o), { tone: 'primary', mark: 'pulse' }), button('Ask now', () => act(() => there(o.id, '/v1/station'))), isOwner() && button('Forget', drop(o), { tone: 'quiet' })),
    isOwner() && h('details', {}, h('summary', {}, 'Change'), form(save, o)));
  const list = region({ class: 'stack' }, () => state.others.map((o) => [o.id, o.name, o.state, o.reason, o.detail, o.address, o.fingerprint, o.station_id, o.version]),
    () => (state.others.length ? state.others.map(one) : card({}, h('h2', {}, 'No other station'), h('p', { class: 'soft' }, 'If you have a second AetherRF station, at home or in another private network, you can look at it from here. One station alone lacks nothing.'))));
  return {
    el: h('div', { class: 'split' }, h('div', { class: 'stack' }, list), h('div', { class: 'stack' }, problem,
      isOwner() ? card({ 'data-testid': 'add-station' }, h('h2', {}, 'Add a station'), h('p', { class: 'soft' }, 'On that station, run task phone:direct once, which opens its encrypted port. Then copy these from its page.'), form(save))
        : note('Only an owner can add one', 'The station keeps a login for each of the others.', '', 'lock'),
      card({}, h('details', {}, h('summary', {}, 'What to know'), h('p', { class: 'soft' }, 'Nothing is copied. The page and your agents ask the other station when someone wants to know, and what it says carries its name. If it is away, this station goes on as always.'),
        h('p', { class: 'soft' }, 'Everybody with a login here can read what the login there may read. Nobody can start or change anything there from here. The guide is docs/OTHER_STATIONS.md.'))))),
    update: () => list.update(),
  };
}
