// Plans one scan. Everything here only reads, until "Start scan" is pressed.
import { h, icon, region, ticking } from '../lib/dom.js';
import { channel, describe, known, reading, reads, tvChannel } from '../lib/bands.js';
import { bytes, countdown, extent, hertz, megahertz, plural, span, stored, when } from '../lib/format.js';
import { get } from '../lib/api.js';
import { allBusy, chosenRadio, onRadio, outOfReach, radioName } from '../lib/radios.js';
import { intention } from '../lib/scan.js';
import { mayUse, nextDuty, now, profile, state, title, waiting } from '../lib/store.js';
import { block, button, card, facts, link, note, page, select } from '../parts/fields.js';
import { radioField } from '../parts/radios.js';
import { blocked } from '../parts/tuning.js';

const waits = [['0', 'Now, or not at all'], ['60', 'Within 1 minute'], ['600', 'Within 10 minutes'], ['3600', 'Within 1 hour']];
const holds = (p, hz) => p.spectrum_sweep && hz >= p.spectrum_sweep.start_hz && hz < p.spectrum_sweep.stop_hz;
const width = (p) => p.spectrum_sweep.stop_hz - p.spectrum_sweep.start_hz;

export async function render({ query }) {
  const hz = Number(query.get('hz')) || 0;
  const recipes = state.profiles.filter(known);
  // A listening recipe takes the station that was asked for, if it is a public broadcast.
  const tuned = (p) => (p?.broadcast_audio && channel(hz)) || (p?.broadcast_tv && tvChannel(hz)?.middle) || 0;
  const shown = (p) => (tuned(p) ? hertz(tuned(p)) : extent(p));
  const asked = profile(query.get('recipe'));
  if (asked && !recipes.includes(asked)) recipes.unshift(asked); // From the finder.
  // The narrowest recipe that covers the frequency looks at it most closely.
  let chosen = asked || recipes.filter((p) => holds(p, hz)).sort((a, b) => width(a) - width(b))[0] || recipes[0];
  let wait = '60';
  let estimate = null;
  let step = null;
  const scan = intention();

  const allowed = () => mayUse(chosen);
  const why = () => blocked() || (!chosen ? 'This station has no recipe.' : !allowed() ? 'This login may not use this recipe.' : outOfReach(chosen));
  const busy = () => step && !step.over && step.phase !== 'unsure' && step.phase !== 'refused';

  async function choose(p) {
    chosen = p;
    estimate = null;
    step = null;
    review.update();
    outcome.update();
    try { estimate = await get(`/v1/profiles/${p.id}/estimate`, onRadio()); } finally { if (chosen === p) review.update(); }
  }

  const picks = h('div', { class: 'picks', role: 'radiogroup', 'aria-label': 'Recipe' }, recipes.map((p) => h('label', { class: 'pick' }, h('strong', {}, p.title || p.id),
    h('input', { type: 'radio', name: 'recipe', checked: p === chosen, onchange: () => choose(p) }), h('span', {}, describe(p)),
    h('span', { class: 'mono' }, p.spectrum_sweep ? `${extent(p)} · ${hertz(p.spectrum_sweep.bin_width_hz)} bins` : `${reads(p) ? 'Messages' : p.iss_sstv ? 'Pictures' : p.broadcast_tv ? 'Television' : 'Sound'} · ${shown(p)}`),
    hz > 0 && holds(p, hz) && h('span', { class: 'small' }, `Covers ${megahertz(hz)} MHz`))));

  const review = region({}, () => [chosen?.id, estimate, wait, why(), nextDuty(), allBusy(chosen)?.id, chosenRadio(), waiting().length, Boolean(busy()), step?.phase === 'unsure'], () => {
    const duty = nextDuty();
    const late = estimate?.next_duty?.delayed_by_ms;
    const conflict = allBusy(chosen) ? ['The receiver is busy now', wait === '0' ? 'This scan would be declined. Allow it to wait.' : `It is running ${title(allBusy(chosen).profile_id)}. This scan waits its turn.`, 'warn']
      : late ? ['A standing duty would wait', `Duty ${estimate.next_duty.duty_id} would start about ${span(late)} late. It is not skipped.`, 'warn'] : ['No schedule conflict expected', 'The station checks again when you start.', 'good'];
    return [h('header', {}, h('h2', {}, 'Review before starting')), chosen && facts([
      ['Requested by', state.me.kind === 'owner' ? 'Owner' : state.me.name || state.me.agent_id], ['Recipe', chosen.title || chosen.id], [chosen.broadcast_audio ? 'Station' : chosen.broadcast_tv ? 'Channel' : reading(chosen) ? 'Frequency' : 'Range', shown(chosen)],
      ['Work limit', `${chosen.broadcast_audio ? `${plural(chosen.broadcast_audio.seconds, 'second')} of sound` : chosen.broadcast_tv ? `${plural(chosen.broadcast_tv.seconds, 'second')} of television` : reading(chosen) ? plural(reading(chosen).seconds, 'second') : plural(chosen.spectrum_sweep.sweeps, 'sweep')} · ${span(chosen.max_duration_seconds * 1000)} at most`],
      chosenRadio() && ['Radio', radioName(chosenRadio())], estimate && ['Expected time', `about ${span(estimate.duration_ms)}`], estimate && ['Storage', `about ${bytes(stored(estimate.spectrum_bytes || 0) + (estimate.audio_bytes || 0) + (estimate.video_bytes || 0))}`],
      duty && ['Next scheduled sweep', h('span', {}, when(duty.next_due_at, true), ' · in ', ticking(() => countdown(Date.parse(duty.next_due_at) - now())))],
    ]), h('hr'), why() ? note('Cannot start now', why(), 'warn', 'lock') : note(conflict[0], conflict[1], conflict[2], conflict[2] === 'good' ? 'check' : 'warn'), h('hr'),
    h('div', { class: 'actions' }, button('Start scan', start, { tone: 'primary', mark: 'play', disabled: Boolean(why()) || Boolean(busy()) }), link(hz ? `#/history?hz=${hz}` : '#/station', 'Cancel')),
    h('p', { class: 'dim small' }, 'Receive only. Nothing is ever transmitted.')];
  });

  const outcome = region({ role: 'status' }, () => step, () => step && card({ is: ['station', 'Your request'], 'data-testid': 'outcome', class: step.phase === 'refused' || step.phase === 'failed' ? 'fault' : '' }, h('div', { class: 'setting' },
    h('div', {}, h('h3', {}, step.text), step.phase === 'queued' && h('p', { class: 'soft' }, 'You can leave this page. The scan keeps its place.')),
    step.job?.observation_id ? link(`#/record/${step.job.observation_id}`, 'Open the record', 'primary', 'records') : icon('pulse'))));

  function start() {
    scan.run({ profile_id: chosen.id, start_within_seconds: Number(wait), ...onRadio(), ...(tuned(chosen) && { tune: { frequency_hz: tuned(chosen) } }) }, (next) => { step = next; outcome.update(); review.update(); });
    review.update();
  }

  if (chosen) await choose(chosen);
  return {
    el: h('div', {}, page('New observation / one scan', hz ? `Check the change at ${megahertz(hz)} MHz` : 'Plan an observation', hz > 0 && link(`#/history?hz=${hz}`, 'Back to history')),
      h('div', { class: 'split' }, h('div', { class: 'stack' }, outcome, card({ is: ['act', 'Choose'] }, h('header', {}, h('div', {}, h('h2', {}, 'Choose a measurement'), h('p', { class: 'soft' }, 'Recipes are fixed and bounded. Each runs once and stops by itself.'))), picks, h('hr'),
        h('div', { class: 'setting' }, h('div', {}, h('h3', {}, 'Start condition'), h('p', { class: 'soft' }, 'Skip this request if it cannot start in time.')), select('Start', waits, wait, (v) => { wait = v; review.update(); })), h('hr'), radioField(() => choose(chosen)),
        h('div', { class: 'setting' }, h('div', {}, h('h3', {}, 'After the observation'), h('p', { class: 'soft' }, 'Standing duties stay in place and continue by themselves.')), icon('check')))),
      h('section', { ...block('station', 'What it costs'), class: 'card', 'data-testid': 'review' }, review))),
    update: () => { review.update(); },
  };
}
