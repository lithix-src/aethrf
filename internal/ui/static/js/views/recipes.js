// The recipes: what each one looks at in plain words, how often, and what it costs. The
// radio settings are one click away, for people who want them.
import { h, swap } from '../lib/dom.js';
import { describe, known, later, reading } from '../lib/bands.js';
import { bytes, every, extent, hertz, range, span, stored } from '../lib/format.js';
import { get, remove, replace } from '../lib/api.js';
import { activeDuties, can, canListen, listener, mayScan, refresh, state } from '../lib/store.js';
import { alarm, badge, button, card, confirm, facts, link, page, select } from '../parts/fields.js';
import { addListener, blockedSound, goLive } from '../parts/golive.js';
import { speaker } from '../lib/sound.js';
import { tube } from '../lib/tube.js';

const cadences = [['0', 'Not scheduled'], ['60', 'Every minute'], ['300', 'Every 5 minutes'], ['900', 'Every 15 minutes'], ['3600', 'Every hour'], ['86400', 'Every day']];
const day = 86400;

export function schedule(recipe, duties, again) {
  const fixed = duties.find((d) => d.source === 'config');
  if (fixed) return h('p', { class: 'dim small' }, `Standing duty ${fixed.id}, from the configuration file.`);
  if (!can('manage')) return null;
  const mine = duties[0];
  const problem = h('div', {});
  const chosen = String(mine?.cadence_seconds || 0);
  const options = cadences.filter(([s]) => s === '0' || Number(s) >= recipe.max_duration_seconds);
  if (!options.some(([s]) => s === chosen)) options.push([chosen, every(Number(chosen))]);
  return h('div', {}, select('Standing duty', options, chosen, async (seconds) => {
    const path = `/v1/admin/duties/${mine?.id || recipe.id}`;
    try {
      await (seconds === '0' ? remove(path) : replace(path, { profile_id: recipe.id, cadence_seconds: Number(seconds) }));
      await refresh();
      await again();
    } catch (err) { swap(problem, alarm(err.message)); }
  }), problem);
}

function show(recipe, estimate, again) {
  const { spectrum_sweep: sweep, broadcast_audio: audio, broadcast_tv: tv } = recipe;
  const messages = reading(recipe);
  const { gains } = sweep || audio || tv || messages;
  const size = stored(estimate.spectrum_bytes || 0) + (estimate.audio_bytes || 0) + (estimate.video_bytes || 0);
  const duties = activeDuties().filter((d) => d.profile_id === recipe.id);
  const perDay = duties.reduce((sum, d) => sum + (size * day) / d.cadence_seconds, 0);
  const own = recipe.source === 'api';
  const problem = h('div', {});
  const drop = async () => {
    if (!await confirm('Delete this recipe?', `“${recipe.title || recipe.id}” disappears from the list. What it measured stays.`, 'Delete recipe')) return;
    try { await remove(`/v1/admin/profiles/${recipe.id}`); await refresh(); await again(); } catch (err) { swap(problem, alarm(err.message)); }
  };
  return card({ is: ['set', 'Recipe'], class: 'recipe', 'data-testid': 'recipe' }, h('header', {}, h('h2', {}, recipe.title || recipe.id), own ? badge('data', 'Custom') : duties.length ? badge('good', 'Standing duty') : badge('', 'On demand')),
    h('p', { class: 'soft' }, describe(recipe)), facts([
      sweep ? ['Frequency range', range(sweep)] : [messages ? 'Frequency' : tv ? 'Channel' : 'Station', extent(recipe)], ['Runs', duties.length ? duties.map((d) => every(d.cadence_seconds)).join(', ') : 'Only when you start it'],
      ['Storage', perDay ? `about ${bytes(perDay)} a day` : `about ${bytes(size)} a ${audio || tv ? 'recording' : recipe.iss_sstv ? 'look, and more with each picture' : messages ? 'reading, and more with many senders' : 'scan'}`], ['Uses the receiver for', `about ${span(estimate.duration_ms)}`],
    ]), schedule(recipe, duties, again),
    h('details', {}, h('summary', {}, 'Hardware Truth'), facts([
      ['Gain', `LNA ${gains.lna_gain_db} dB, VGA ${gains.vga_gain_db} dB`], ['Front-end amp', gains.amp_enabled ? 'on' : 'off'], ['Antenna power', gains.bias_tee_enabled ? 'on, 3.3 V' : 'off'],
      ...(sweep ? [['Bin width asked for', hertz(sweep.bin_width_hz)], ['Bin width applied', `${hertz(estimate.bin_width_hz)}, ${estimate.bin_count.toLocaleString('en-US')} bins`], ['Sweeps in one scan', sweep.sweeps], ['Sampling', '20 MS/s, 15 MHz filter (fixed)']] : [audio ? ['Sound', `${audio.seconds} s, 32 kHz mono`] : tv ? ['Video', `${tv.seconds} s, at most 720 lines`] : [recipe.iss_sstv ? 'Looks for' : 'Reads for', `${messages.seconds} s`], ['Sampling', `8 MS/s, ${tv ? 7 : 6} MHz filter (fixed)`]]),
      ['Stopped after', span(recipe.max_duration_seconds * 1000)], ['Recipe ID', h('span', { class: 'mono' }, recipe.id)],
    ])), h('div', { class: 'actions' }, h('span', { onclick: () => { if (audio && !blockedSound()) speaker.on(); if (tv) tube.expect(); } }, goLive(recipe, audio ? 'Listen live' : tv ? 'Watch live' : recipe.iss_sstv ? 'Look live' : messages ? 'Read live' : 'Go live')), link(`#/plan?recipe=${recipe.id}`, audio || tv ? 'Record now' : recipe.iss_sstv ? 'Look once' : messages ? 'Read once' : 'Plan a scan', mayScan() ? '' : 'off'), sweep ? link(`#/station?recipe=${recipe.id}`, 'Latest reading') : link(`#/records?recipe=${recipe.id}`, 'Its records'), own && can('manage') && button('Delete', drop, { tone: 'quiet-danger' })), problem);
}

export async function render({ again }) {
  const recipes = state.profiles.filter(known);
  const estimates = await Promise.all(recipes.map((p) => get(`/v1/profiles/${p.id}/estimate`)));
  const missing = state.classes.filter((c) => !c.available && later[c.class]);
  return {
    el: h('div', {}, page('Recipes / what this station can observe', 'Recipes', link('#/find', 'Find more kinds', '', 'search'), canListen() && !listener() && can('manage') && addListener(0, again)), recipes.length ? h('div', { class: 'grid' }, recipes.map((p, i) => show(p, estimates[i], again))) : h('p', { class: 'soft' }, 'The configuration file has no recipe.'),
      missing.length > 0 && [h('h2', { class: 'after' }, 'Not available yet'), h('p', { class: 'soft' }, 'These need decoding software that this version does not include. They are listed so that nobody waits for them.'),
        h('div', { class: 'grid' }, missing.map((c) => card({ is: ['know', 'Later'] }, h('header', {}, h('h3', {}, later[c.class][0]), badge('', 'Later')), h('p', { class: 'soft' }, later[c.class][1]))))]),
  };
}
