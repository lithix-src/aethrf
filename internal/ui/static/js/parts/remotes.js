// "My remotes": an owner presses a remote of their own a few times, sees what the station
// heard, and confirms that it is theirs. Hearing a remote never registers it.
import { h, region, swap, ticking } from '../lib/dom.js';
import { countdown, db, hertz, when } from '../lib/format.js';
import { get, post, remove } from '../lib/api.js';
import { isOwner, now, state } from '../lib/store.js';
import { alarm, badge, button, card, confirm, facts, note, select } from './fields.js';
import { kindOf } from './devices.js';

const root = '/v1/admin/devices';
const usual = { 315: 'Most car keys and garage doors in North America', 390: 'Many older garage doors', 433.92: 'Outlets, gates, and cars from Europe and Asia', 319.5: 'Some alarm systems (GE, Interlogix)', 345: 'Some alarm systems (Honeywell, 2GIG)', 915: 'Few remotes. Mostly sensors' };
const codeWords = { fixed: 'The same with every press', rolling: 'Another one with every press', unknown: 'Not known if it changes' };

const over = {
  several: ['More than one remote was pressed', 'So the station cannot tell which one is yours. Wait until it is quiet, and press only your own.'],
  no_code: ['This remote cannot be registered', 'It sends no number of its own, so the station could not tell it from others of its kind.'],
  nothing: ['No remote was heard three times', 'Hold it close to the antenna, and press it for a second each time. If that does not help, try another frequency. It is often printed on the back, or below the battery.'],
  failed: ['The station could not listen', 'The receiver did not work, or was stopped. Try again.'],
};

const canRead = () => state.classes.some((c) => c.class === 'ism_sensors' && c.available);
const frequencies = () => state.finds.map((e) => e.decoder?.ism_sensors?.frequency_hz).filter(Boolean).sort((a, b) => a - b);

// listening is also when more than one remote was heard, until the time is over.
const listening = (d) => d.state === 'listening' || (d.state === 'several' && Boolean(d.ends_at));

export async function remotes(hz) {
  if (!isOwner()) return { el: note('Only an owner can do this', 'Registering a remote shows its code. So no other login may do it, whatever its level is, and no agent.', '', 'lock') };
  let [mine, found] = await Promise.all([get(root).then((r) => r.devices), get(`${root}/discovery`)]);
  let chosen = frequencies().includes(hz) ? hz : 315_000_000;
  let here = true;
  let timer = 0;
  const problem = h('div', {});
  const act = async (what) => {
    swap(problem);
    try { await what(); } catch (err) { swap(problem, alarm(err.message)); }
    list.update();
    guide.update();
    next();
  };
  const ask = async () => { found = await get(`${root}/discovery`); };
  function next() {
    clearTimeout(timer);
    if (here && (listening(found) || ['waiting', 'found'].includes(found.state))) timer = setTimeout(() => act(ask), 700);
  }

  const start = () => act(async () => { found = await post(`${root}/discovery`, { frequency_hz: chosen }); });
  const stop = () => act(async () => { found = await remove(`${root}/discovery`); });

  // The name stays while the page asks again, because this part is only drawn anew if something changed.
  function candidate(c) {
    const name = h('input', { type: 'text', required: true, maxlength: 60, autocomplete: 'off', placeholder: 'Garage door' });
    const submit = (event) => {
      event.preventDefault();
      if (!name.value.trim()) return;
      act(async () => {
        await post(root, { discovery_id: found.id, name: name.value.trim() });
        [mine, found] = [(await get(root)).devices, await get(`${root}/discovery`)];
      });
    };
    return [h('h3', {}, 'This is what the station heard'), facts([['Kind', kindOf(c)], ['Name in the decoder', c.model], c.button && ['Button', c.button], ['Its code', codeWords[c.code_type]], ['Strength', db(c.level_db)]]),
      c.registered_as ? [note('You already have it', `It is registered as “${c.registered_as}”.`, 'good', 'check'), h('div', {}, button('Done', stop))]
        : h('form', { class: 'stack', onsubmit: submit }, h('p', {}, 'Is it the one you just pressed, and is it yours? Only then give it a name.'), h('label', { class: 'field' }, h('span', {}, 'Name'), name),
          h('div', { class: 'actions' }, h('button', { class: 'button primary' }, 'It is mine, register it'), button('Not mine', stop)),
          h('p', { class: 'dim small' }, 'Nothing is kept until you do. The station forgets it at ', when(c.expires_at), '.'))];
  }

  const guide = region({ class: 'stack', role: 'status', 'data-testid': 'discovery' }, () => [found.id, found.state, found.presses, found.ends_at, chosen], () => {
    if (found.state === 'found') return candidate(found.candidate);
    if (found.state === 'waiting') return [h('h3', {}, 'Waiting for the receiver'), h('p', { class: 'soft' }, 'Something else is running. This starts by itself.'), h('div', {}, button('Cancel', stop))];
    if (listening(found)) {
      return [h('h3', {}, `Press your remote ${found.presses_needed} times`), h('p', {}, `Hold it close to the antenna and press the same button, about 3 seconds apart, within ${found.within_seconds} seconds.`),
        h('div', { class: 'presses', role: 'img', 'aria-label': `${found.presses} of ${found.presses_needed} presses heard` }, Array.from({ length: found.presses_needed }, (_, i) => h('span', { class: i < found.presses ? 'on' : '' }, String(i + 1)))),
        h('p', { class: 'soft' }, found.presses ? `${found.presses} of ${found.presses_needed} heard.` : 'Nothing heard yet.', found.ends_at && [' Still listening for ', ticking(() => countdown(Date.parse(found.ends_at) - now())), '.']),
        found.state === 'several' && note(...over.several, 'warn', 'warn'), h('div', {}, button('Stop', stop, { tone: 'danger', mark: 'stop' }))];
    }
    return [over[found.state] && note(...over[found.state], 'warn', 'warn'),
      select('Frequency', frequencies().map((f) => [String(f), `${hertz(f)}: ${usual[f / 1e6] || 'Remotes and sensors'}`]), String(chosen), (v) => { chosen = Number(v); }),
      h('p', { class: 'soft small' }, 'Take a remote that belongs to you, and go near the antenna. The station then listens for up to 2 minutes. Scheduled scans wait until it is done.'),
      h('div', {}, button(over[found.state] ? 'Try again' : 'Start listening', start, { tone: 'primary', mark: 'live', disabled: !canRead() })),
      !canRead() && h('p', { class: 'soft small' }, 'This station cannot read remotes: rtl_433 is not installed. The container image has it.')];
  });

  function one(d) {
    const code = h('div', {});
    const show = async () => {
      try {
        const { parts } = await get(`${root}/${d.id}/code`);
        swap(code, facts(parts.map((p) => [p.name, h('span', { class: 'mono' }, p.value)]), { 'data-testid': 'code' }), h('p', { class: 'dim small' }, 'Whoever knows this can copy the remote. Keep it to yourself.'), button('Hide the code', () => swap(code, button('Show the code', show))));
      } catch (err) { swap(code, alarm(err.message)); }
    };
    if (d.code_kept) swap(code, button('Show the code', show));
    const drop = async () => {
      if (await confirm('Remove this remote?', `The station forgets “${d.name}” and its code. Records keep the name.`, 'Remove')) act(async () => { await remove(`${root}/${d.id}`); mine = (await get(root)).devices; });
    };
    return card({ is: ['heard', 'Your remote'], 'data-testid': 'my-remote' }, h('header', {}, h('h3', {}, d.name), badge('good', 'Yours')), facts([['Kind', kindOf(d)], ['Name in the decoder', d.model], ['Its code', codeWords[d.code_type]], ['Registered', when(d.registered_at)]]),
      !d.code_kept && h('p', { class: 'soft small' }, 'Its code changes with every press, so the station only recognizes it and has no code to show.'), code, h('div', {}, button('Remove', drop, { tone: 'quiet' })));
  }
  const list = region({ class: 'stack' }, () => mine, () => (mine.length ? mine.map(one) : h('p', { class: 'soft' }, 'None yet.')));

  next();
  return {
    el: h('div', { class: 'split' }, h('div', { class: 'stack' }, card({ is: 'act' }, h('h2', {}, 'Add a remote of your own'), problem, guide)),
      h('div', { class: 'stack' }, card({ is: 'set' }, h('h2', {}, 'Your remotes'), h('p', { class: 'soft' }, 'Records and the live view call them by name. Only here, and only for an owner, is a code ever shown.')), list)),
    close: () => { here = false; clearTimeout(timer); },
  };
}
