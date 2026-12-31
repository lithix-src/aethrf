// The short list of broadcasts to choose from. A refresh renews it (parts/refresh.js), and only the
// buttons of the channels use the receiver here.
import { h, region, ticking } from '../lib/dom.js';
import { tvChannel } from '../lib/bands.js';
import { span, when } from '../lib/format.js';
import { forget, keep, kind, renew, short } from '../lib/known.js';
import { can, now } from '../lib/store.js';
import { alarm, badge, button } from './fields.js';

const states = {
  here: ['good', 'Arrives'], missed: ['', 'Not in the newest look'], old: ['', 'Nobody looked today'],
  gone: ['', 'Does not arrive now'], not_checked: ['', 'Not checked'], unreadable: ['warn', 'Could not be received'],
};
const digits = (hz) => String(tvChannel(hz)?.number || Number((hz / 1e6).toFixed(3)));

// channelList lists the types in `titles`, which gives each a heading. play starts a frequency, tuned
// returns the one that plays now, and blocked why nothing can be played. The element has an update().
export function channelList(titles, { play, tuned, blocked, verb }) {
  const types = Object.keys(titles);
  const all = () => types.map(kind);
  let open = false;
  const whole = new Set(); // The types of which someone wants to see all.
  let problem = '';

  const attempt = (act) => async () => {
    problem = '';
    try { await act(); } catch (err) { problem = err.message; }
    draw.now();
  };

  // Those that only another source found say whose word that is.
  const sources = (c) => (['gone', 'not_checked'].includes(c.state) ? c.detected_by.filter((d) => d.by === 'source' && d.state === 'found').map((d) => d.name) : []);
  const from = (c) => sources(c).join(', ');
  const say = (c) => (from(c) ? ['', c.state === 'gone' ? 'Not at the station' : 'The station has not looked'] : states[c.state]);
  const told = (d) => `${d.by === 'station' ? 'The station' : d.name}: ${{ found: d.basis === 'person' ? 'comes in, someone said' : 'found', nothing: 'does not come in', not_looked: d.by === 'station' ? 'has not looked' : 'could not try' }[d.state]}${d.found_at && d.state === 'found' ? `, ${when(d.found_at)}` : ''}`;

  const one = (c) => h('button', { type: 'button', class: c.state === 'here' ? '' : 'faint', 'data-state': c.state, 'aria-pressed': String(tuned() === c.frequency_hz), disabled: Boolean(blocked()), title: `${c.title}: ${say(c)[1]}${from(c) ? `, found by ${from(c)}` : ''}${c.kept ? ', kept' : ''}`, onclick: () => play(c.frequency_hz) },
    digits(c.frequency_hz), c.kept && h('span', { 'aria-hidden': 'true' }, ' ★'), (c.name || from(c)) && h('small', {}, [c.name, from(c)].filter(Boolean).join(' · ')));

  const row = (c) => {
    const name = c.kept && can('manage') && h('input', { type: 'text', maxlength: 40, value: c.name || '', placeholder: 'Name', 'aria-label': `Name of ${c.title}`, onchange: attempt(() => keep(c.frequency_hz, name.value.trim())) });
    return h('li', { 'data-testid': 'channel', 'data-hz': c.frequency_hz }, h('div', {}, h('strong', {}, c.title, !name && c.name && ` · ${c.name}`), h('span', { class: 'soft small', 'data-testid': 'who' }, c.detected_by.map(told).join('. '))),
      h('div', { class: 'look-row' }, badge(...say(c)), name, can('manage') && button(c.kept ? 'Kept ★' : 'Keep ☆', attempt(() => (c.kept ? forget(c.frequency_hz) : keep(c.frequency_hz, c.name))), { tone: 'small', 'aria-pressed': String(c.kept), 'aria-label': `Keep ${c.title} in the list` }), button(verb, () => play(c.frequency_hz), { tone: 'small', disabled: Boolean(blocked()), 'aria-label': `${verb}: ${c.title}` })));
  };

  const section = (k) => h('div', { class: 'stack tight', 'data-testid': 'channels', 'data-type': k.type }, h('p', { class: 'label' }, titles[k.type]),
    k.channels.length ? h('div', { class: 'signals' }, (whole.has(k.type) ? k.channels : short(k)).map(one)) : h('p', { class: 'soft small' }, k.looked_at ? 'None arrived in the newest looks.' : 'Nobody has looked here yet. Refresh looks for it.'),
    !whole.has(k.type) && k.channels.length > short(k).length && h('div', {}, button(`${k.channels.length - short(k).length} more`, () => { whole.add(k.type); draw.now(); }, { tone: 'small', 'aria-label': `Show ${k.channels.length - short(k).length} more` })),
    k.unreadable.length > 0 && h('p', { class: 'dim small', 'data-testid': 'unreadable' }, `On the air, but could not be received in the last hours: ${k.unreadable.map((c) => digits(c.frequency_hz)).join(', ')}.`));

  // How old the oldest part of the list is. One type that nobody looked at is said in its section.
  const age = () => {
    const times = all().map((k) => k.looked_at).filter(Boolean).sort();
    return times.length > 0 && h('p', { class: 'dim small' }, ticking(() => `Looked ${span(Math.max(0, now() - Date.parse(times[0])))} ago`));
  };

  const acts = () => [tuned(), blocked(), problem];
  const el = region({ class: 'stack', 'data-testid': 'channel-list' }, () => [all(), acts()], () => {
    const rows = all().flatMap((k) => k.channels);
    return [all().map(section),
      age(), problem && alarm(problem),
      rows.length > 0 && h('details', { open, ontoggle: (event) => { open = event.target.open; } }, h('summary', {}, can('manage') ? `All ${rows.length}, to keep or name` : `All ${rows.length}`),
        h('ul', { class: 'list' }, rows.map(row)))];
  });
  // What the records say may wait, and what someone does may not: a button never moves away under a pointer.
  let shown = JSON.stringify(acts());
  const redraw = el.update;
  const draw = { now() { shown = JSON.stringify(acts()); redraw(); } };
  el.update = () => {
    renew();
    const did = JSON.stringify(acts()) !== shown;
    if (!did && ((matchMedia('(hover: hover)').matches && el.matches(':hover')) || el.contains(document.activeElement))) return;
    draw.now();
  };
  return el;
}
