// The short list of broadcasts to choose from, with the button that looks for more. Only that
// button and the ones of the channels use the receiver.
import { h, region, ticking } from '../lib/dom.js';
import { replace } from '../lib/api.js';
import { tvChannel } from '../lib/bands.js';
import { every, plural, span, when } from '../lib/format.js';
import { forget, keep, kind, load, renew, short } from '../lib/known.js';
import { allBusy, onRadio } from '../lib/radios.js';
import { intention } from '../lib/scan.js';
import { can, now, profile, refresh } from '../lib/store.js';
import { alarm, badge, button } from './fields.js';
import { blockedScan } from './found.js';

const OFTEN = 1800; // Seconds.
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
  let problem = '';
  let steps = [];

  const attempt = (act) => async () => {
    problem = '';
    try { await act(); } catch (err) { problem = err.message; }
    draw.now();
  };

  // One job for each recipe that looks at a part of the bands.
  const looks = () => [...new Set(all().flatMap((k) => k.look_with))].map(profile).filter((p) => p && !blockedScan(p));
  const looking = () => steps.some((s) => !s.over && !['refused', 'unsure'].includes(s.phase));
  const playing = () => looks().some((p) => allBusy(p)?.live);
  const whyNot = () => (looks().length ? playing() ? 'Something is playing. Stop it to look for channels.' : '' : blockedScan(profile(all().flatMap((k) => k.look_with)[0])) || 'This login may not look for channels.');
  function look() {
    problem = '';
    steps = looks().map(() => ({}));
    looks().forEach((p, i) => intention().run({ profile_id: p.id, start_within_seconds: 600, ...onRadio() }, async (step) => {
      steps[i] = step;
      if (!looking()) await load().catch(() => {});
      draw.now();
    }));
  }
  const outcome = () => {
    if (looking()) return `Looking. ${steps.filter((s) => s.over).length} of ${plural(steps.length, 'scan')} done.`;
    return steps.find((s) => s.phase !== 'succeeded')?.text || '';
  };

  // Whoever moves around has the station look by itself.
  const unscheduled = () => all().filter((k) => k.look_with.length && !k.looks_every_seconds);
  const schedulable = () => can('manage') && unscheduled().length > 0;
  const schedule = attempt(async () => {
    for (const id of new Set(unscheduled().flatMap((k) => k.look_with))) await replace(`/v1/admin/duties/${id}`, { profile_id: id, cadence_seconds: OFTEN });
    await Promise.all([refresh(), load()]);
  });

  const one = (c) => h('button', { type: 'button', class: c.state === 'here' ? '' : 'faint', 'data-state': c.state, 'aria-pressed': String(tuned() === c.frequency_hz), disabled: Boolean(blocked()), title: `${c.title}: ${states[c.state][1]}${c.kept ? ', kept' : ''}`, onclick: () => play(c.frequency_hz) },
    digits(c.frequency_hz), c.kept && h('span', { 'aria-hidden': 'true' }, ' ★'), c.name && h('small', {}, c.name));

  const row = (c) => {
    const name = c.kept && can('manage') && h('input', { type: 'text', maxlength: 40, value: c.name || '', placeholder: 'Name', 'aria-label': `Name of ${c.title}`, onchange: attempt(() => keep(c.frequency_hz, name.value.trim())) });
    return h('li', { 'data-testid': 'channel', 'data-hz': c.frequency_hz }, h('div', {}, h('strong', {}, c.title, !name && c.name && ` · ${c.name}`), h('span', { class: 'soft small' }, c.seen_at ? `Last arrived ${when(c.seen_at)}` : 'Never seen here')), 
      h('div', { class: 'look-row' }, badge(...states[c.state]), name, can('manage') && button(c.kept ? 'Kept ★' : 'Keep ☆', attempt(() => (c.kept ? forget(c.frequency_hz) : keep(c.frequency_hz, c.name))), { tone: 'small', 'aria-pressed': String(c.kept), 'aria-label': `Keep ${c.title} in the list` }), button(verb, () => play(c.frequency_hz), { tone: 'small', disabled: Boolean(blocked()), 'aria-label': `${verb}: ${c.title}` })));
  };

  const section = (k) => h('div', { class: 'stack tight', 'data-testid': 'channels', 'data-type': k.type }, h('p', { class: 'label' }, titles[k.type]),
    k.channels.length ? h('div', { class: 'signals' }, short(k).map(one)) : h('p', { class: 'soft small' }, k.looked_at ? 'None arrived in the newest looks.' : 'Nobody has looked yet.'),
    k.unreadable.length > 0 && h('p', { class: 'dim small', 'data-testid': 'unreadable' }, `On the air, but could not be received in the last hours: ${k.unreadable.map((c) => digits(c.frequency_hz)).join(', ')}.`));

  // How old the oldest part of the list is. One type that nobody looked at is said in its section.
  const age = () => {
    const times = all().map((k) => k.looked_at).filter(Boolean).sort();
    return times.length > 0 && h('span', { class: 'dim small' }, ticking(() => `Looked ${span(Math.max(0, now() - Date.parse(times[0])))} ago`), !unscheduled().length && `, looks ${every(Math.max(...all().map((k) => k.looks_every_seconds)))}`);
  };

  const acts = () => [tuned(), blocked(), whyNot(), outcome(), problem, unscheduled().length];
  const el = region({ class: 'stack', 'data-testid': 'channel-list' }, () => [all(), acts()], () => {
    const rows = all().flatMap((k) => k.channels);
    const why = whyNot();
    return [all().map(section),
      h('div', { class: 'look-row' }, button(looking() ? 'Looking' : 'Look now', look, { mark: 'search', tone: 'small', disabled: Boolean(why) || looking(), title: why || undefined }), age()),
      why && h('p', { class: 'dim small' }, why), outcome() && h('p', { class: 'soft small', role: 'status', 'data-testid': 'looking' }, outcome()), problem && alarm(problem),
      (rows.length > 0 || schedulable()) && h('details', { open, ontoggle: (event) => { open = event.target.open; } }, h('summary', {}, rows.length ? `All ${rows.length} and settings` : 'Settings'),
        schedulable() && h('div', { class: 'look-row' }, button('Look every 30 minutes', schedule, { tone: 'small' }), h('span', { class: 'dim small' }, 'Keeps this list current by itself, for example when the station moves.')),
        rows.length > 0 && h('ul', { class: 'list' }, rows.map(row)))];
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
