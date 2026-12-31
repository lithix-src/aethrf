// The radios of the station: a list of them, a field to choose one, and the page in Settings
// where an owner adds more.
import { h, region, swap } from '../lib/dom.js';
import { get, post, remove, replace } from '../lib/api.js';
import { fault } from '../lib/faults.js';
import { chooseRadio, chosenRadio, isBroken, isBusy, radio, rangeOf, several } from '../lib/radios.js';
import { can, isOwner, refresh, simulated, state, title } from '../lib/store.js';
import { alarm, badge, button, card, confirm, facts, link, note, select } from './fields.js';

export function stateBadge(r) {
  if (state.station.hold) return badge('bad', 'Held');
  if (isBroken(r)) return badge('warn', fault(r.reason).title);
  if (isBusy(r)) return badge('data', r.stop_requested ? 'Stopping' : 'Working');
  return r.state === 'unknown' ? badge('', 'Not used yet') : badge('good', 'Free');
}

// radioList says what each radio is doing. It is nothing with a single one.
export const radioList = () => several() && h('ul', { class: 'list', 'data-testid': 'radios' }, state.radios.map((r) => {
  const job = state.jobs.find((j) => j.id === r.active_job_id);
  return h('li', {}, h('div', {}, h('strong', {}, r.name), h('span', { class: 'soft small' }, job ? title(job.profile_id) : r.antenna.name)), stateBadge(r));
}));

// radioField lets someone choose a radio for what they start. `changed` is called afterwards.
export const radioField = (changed) => several() && select('Radio', [['', 'Any that is free'], ...state.radios.map((r) => [r.id, r.name])], chosenRadio(), (id) => { chooseRadio(id); changed?.(); }, { 'data-testid': 'radio' });

const root = '/v1/admin/receivers';

// slug makes an ID from a name. An ID stays with its radio for good, so it must be new.
function slug(name) {
  const base = name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^[^a-z]+|-+$/g, '').slice(0, 40) || 'radio';
  return radio(base) || base === 'main' ? `${base}-${Date.now().toString(36).slice(-4)}` : base;
}

const keyInput = (required) => h('input', { type: 'password', required, maxlength: 120, autocomplete: 'off', placeholder: 'rfr_…' });

export async function radiosPage() {
  const load = async () => (can('audit') ? (await get(`${root}/connected`)).connected : []);
  let connected = await load();
  const problem = h('div', {});
  const act = async (what) => {
    swap(problem);
    let done = true;
    try { await what(); } catch (err) { done = false; swap(problem, alarm(err.message)); }
    try { [connected] = await Promise.all([load(), refresh()]); } catch (err) { swap(problem, alarm(err.message)); }
    list.update();
    plugged.update();
    return done;
  };

  const drop = (r) => async () => {
    if (await confirm('Remove this radio?', `The station stops using “${r.name}”. Its records stay, and you can add it again.`, 'Remove')) act(() => remove(`${root}/${r.id}`));
  };
  let restarting = ''; // The ID of a radio.
  const restart = (r) => async () => {
    restarting = r.id;
    list.update();
    let said;
    await act(async () => { said = await post(`${root}/${r.id}/restart`); });
    restarting = '';
    list.update();
    if (said) swap(problem, said.came_back ? note('The HackRF is back', 'Scan or play something to see whether it receives again. If it does not, check the antenna and its connector.', 'good', 'check') : alarm(`The HackRF restarted, but did not come back. ${said.detail}`));
  };
  const again = (r) => r.kind === 'hackrf' && !simulated() && can('manage')
    && button(restarting === r.id ? 'Restarting…' : 'Restart HackRF', restart(r), { tone: 'quiet', disabled: restarting !== '' || isBusy(r) || !!state.station.hold, title: 'If it receives only noise. Nothing has to be unplugged' });
  function keyForm(r) {
    const key = keyInput(true);
    const submit = async (event) => {
      event.preventDefault();
      const form = event.target;
      if (await act(() => replace(`${root}/${r.id}`, { kind: r.kind, name: r.name, address: r.address, key: key.value.trim() }))) form.reset();
    };
    return h('details', { 'data-testid': 'radio-key' }, h('summary', {}, r.protected ? 'Enter a new key' : 'Protect this link'),
      h('form', { class: 'stack', onsubmit: submit }, h('p', { class: 'soft' }, 'On the computer with the radio, start rtl_tcp without -a, and beside it: ', h('span', { class: 'mono' }, `aetherrf share-radio --listen ${r.address}`), '. It shows the key.'),
        h('label', { class: 'field' }, h('span', {}, 'Its key'), key), h('div', {}, h('button', { class: 'button primary' }, 'Use this key'))));
  }
  const one = (r) => card({ is: ['station', 'Radio'], 'data-testid': 'one-radio', 'data-id': r.id }, h('header', {}, h('h3', {}, r.name), stateBadge(r)), facts([
    ['Kind', r.model], ['Receives', rangeOf(r)], r.serial && ['Serial', h('span', { class: 'mono' }, r.serial)], r.address && ['Address', h('span', { class: 'mono' }, r.address)], 'protected' in r && ['Link', r.protected ? 'Encrypted, and only for your station' : 'Not protected: everyone in your network can use it'], ['Antenna', r.antenna.assumed ? `${r.antenna.name}, assumed` : r.antenna.name], ['ID in records', h('span', { class: 'mono' }, r.id)],
  ]), isBroken(r) && note(fault(r.reason, r.kind).short, r.detail || fault(r.reason, r.kind).fix, 'warn', 'warn'),
  r.address && isOwner() && keyForm(r), r.id === 'main' ? h('p', { class: 'dim small' }, 'The first radio of the station. It cannot be removed, only replaced by another one: see Station health. Its antenna is set under Find.')
    : null, can('manage') && h('div', { class: 'actions' }, again(r), r.id !== 'main' && button('Remove', drop(r), { tone: 'quiet' })));
  const list = region({ class: 'stack' }, () => [state.radios, state.station.hold, restarting], () => state.radios.map(one));

  // The names stay while the page asks again, because a form is only drawn anew if something changed.
  function add(f, more = () => ({ serial: f.serial }), first) {
    const name = h('input', { type: 'text', required: true, maxlength: 60, autocomplete: 'off', placeholder: 'In the attic' });
    const antenna = h('input', { type: 'text', maxlength: 100, autocomplete: 'off', placeholder: 'Discone' });
    const submit = async (event) => {
      event.preventDefault();
      if (!name.value.trim()) return;
      const its = antenna.value.trim() && { antenna: { name: antenna.value.trim() } };
      const form = event.target;
      if (await act(() => replace(`${root}/${slug(name.value.trim())}`, { kind: f.kind, name: name.value.trim(), ...more(), ...its }))) form.reset();
    };
    return h('form', { class: 'stack', onsubmit: submit }, first, h('label', { class: 'field' }, h('span', {}, 'Name'), name), h('label', { class: 'field' }, h('span', {}, 'Its antenna, if you know it'), antenna),
      h('div', {}, h('button', { class: 'button primary' }, 'Add this radio')));
  }
  const plugged = region({ class: 'stack', 'data-testid': 'connected' }, () => connected, () => {
    const others = connected.filter((f) => !f.receiver_id);
    if (!others.length) return h('p', { class: 'soft' }, 'No other radio is plugged into this computer.');
    return others.map((f) => h('div', { class: 'stack', 'data-testid': 'found-radio' }, h('h3', {}, f.model), f.serial && h('p', { class: 'mono small' }, f.serial),
      !f.usable ? note('Cannot be used', f.detail, 'warn', 'warn') : can('manage') ? add(f) : h('p', { class: 'soft' }, 'This login cannot add radios.')));
  });
  function elsewhere() {
    const address = h('input', { type: 'text', required: true, maxlength: 250, autocomplete: 'off', autocapitalize: 'off', spellcheck: 'false', placeholder: '192.168.1.20:1234' });
    const key = keyInput(false);
    return card({ is: 'set', 'data-testid': 'elsewhere' }, h('header', {}, h('h2', {}, 'On another computer')),
      h('p', { class: 'soft' }, 'An RTL-SDR on another computer of your home network, such as a Raspberry Pi near the antenna. rtl_tcp has to run there, and beside it aetherrf share-radio, which shows the address and the key.'),
      add({ kind: 'rtl_tcp' }, () => ({ address: address.value.trim(), ...(key.value.trim() && { key: key.value.trim() }) }), [h('label', { class: 'field' }, h('span', {}, 'Its IP address or name, and the port'), address),
        h('label', { class: 'field' }, h('span', {}, 'Its key'), key)]),
      h('details', {}, h('summary', {}, 'What to know'), h('p', { class: 'soft' }, 'With the key, the link is encrypted and only your station can use that radio. Without share-radio it also works, with rtl_tcp -a 192.168.1.20 there and no key here, but then everyone in your network can use it. Never make it reachable from the internet.'),
        h('p', { class: 'soft' }, 'The station connects only when it scans or plays with this radio. It cannot check which radio is there, and its records say so. It needs about 5 MB each second, so a cable is better than Wi-Fi.')));
  }

  return {
    el: h('div', { class: 'split' }, h('div', { class: 'stack' }, list), h('div', { class: 'stack' }, problem,
      card({ is: 'set' }, h('header', {}, h('h2', {}, 'Add a radio'), button('Look again', () => act(async () => {}), { mark: 'search' })),
        h('p', { class: 'soft' }, 'Radios work at the same time, each with its own antenna. Looking only asks the computer what is plugged in, and uses no radio.'), plugged),
      isOwner() && !simulated() && elsewhere(),
      card({ is: 'know' }, h('details', {}, h('summary', {}, 'Which one does a scan use?'), h('p', { class: 'soft' }, 'The first free one that can do it, the main radio before others. Where you start a scan, you can choose one. Each record names its radio.'),
        h('p', { class: 'soft' }, 'Two radios on one USB 2 hub may lose samples. Give each its own port, on another controller if possible.'))), link('#/health', 'Station health', '', 'pulse'))),
    update: () => list.update(),
  };
}
