// The recipes: what each one looks at in plain words, how often, and what it costs. The
// radio settings are one click away, for people who want them.
import { h, swap } from '../lib/dom.js';
import { describe, later } from '../lib/bands.js';
import { bytes, every, hertz, range, span, stored } from '../lib/format.js';
import { get, remove, replace } from '../lib/api.js';
import { activeDuties, can, mayScan, refresh, state } from '../lib/store.js';
import { alarm, badge, button, card, confirm, facts, link, page, select } from '../parts/fields.js';

const cadences = [['0', 'Not scheduled'], ['60', 'Every minute'], ['300', 'Every 5 minutes'], ['900', 'Every 15 minutes'], ['3600', 'Every hour'], ['86400', 'Every day']];
const day = 86400;

function schedule(recipe, duties, again) {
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
  const sweep = recipe.spectrum_sweep;
  const duties = activeDuties().filter((d) => d.profile_id === recipe.id);
  const perDay = duties.reduce((sum, d) => sum + (stored(estimate.spectrum_bytes) * day) / d.cadence_seconds, 0);
  const own = recipe.source === 'api';
  const problem = h('div', {});
  const drop = async () => {
    if (!await confirm('Delete this recipe?', `“${recipe.title || recipe.id}” disappears from the list. What it measured stays.`, 'Delete recipe')) return;
    try { await remove(`/v1/admin/profiles/${recipe.id}`); await refresh(); await again(); } catch (err) { swap(problem, alarm(err.message)); }
  };
  return card({ class: 'recipe', 'data-testid': 'recipe' }, h('header', {}, h('h2', {}, recipe.title || recipe.id), own ? badge('data', 'Custom') : duties.length ? badge('good', 'Standing duty') : badge('', 'On demand')),
    h('p', { class: 'soft' }, describe(recipe)), facts([
      ['Frequency range', range(sweep)], ['Runs', duties.length ? duties.map((d) => every(d.cadence_seconds)).join(', ') : 'Only when you start it'],
      ['Storage', perDay ? `about ${bytes(perDay)} a day` : `about ${bytes(stored(estimate.spectrum_bytes))} a scan`], ['Uses the receiver for', `about ${span(estimate.duration_ms)}`],
    ]), schedule(recipe, duties, again),
    h('details', {}, h('summary', {}, 'Hardware Truth'), facts([
      ['Gain', `LNA ${sweep.gains.lna_gain_db} dB, VGA ${sweep.gains.vga_gain_db} dB`], ['Front-end amp', sweep.gains.amp_enabled ? 'on' : 'off'], ['Antenna power', sweep.gains.bias_tee_enabled ? 'on, 3.3 V' : 'off'],
      ['Bin width asked for', hertz(sweep.bin_width_hz)], ['Bin width applied', `${hertz(estimate.bin_width_hz)}, ${estimate.bin_count.toLocaleString('en-US')} bins`], ['Sweeps in one scan', sweep.sweeps], ['Stopped after', span(recipe.max_duration_seconds * 1000)],
      ['Sampling', '20 MS/s, 15 MHz filter (fixed)'], ['Recipe ID', h('span', { class: 'mono' }, recipe.id)],
    ])), h('div', { class: 'actions' }, link(`#/plan?recipe=${recipe.id}`, 'Plan a scan', mayScan() ? 'primary' : ''), link(`#/station?recipe=${recipe.id}`, 'Latest reading'), own && can('manage') && button('Delete', drop, { tone: 'quiet-danger' })), problem);
}

export async function render({ again }) {
  const recipes = state.profiles.filter((p) => p.spectrum_sweep);
  const estimates = await Promise.all(recipes.map((p) => get(`/v1/profiles/${p.id}/estimate`)));
  const missing = state.classes.filter((c) => !c.available && later[c.class]);
  return {
    el: h('div', {}, page('Recipes / what this station can observe', 'Recipes'), recipes.length ? h('div', { class: 'grid' }, recipes.map((p, i) => show(p, estimates[i], again))) : h('p', { class: 'soft' }, 'The configuration file has no recipe.'),
      missing.length > 0 && [h('h2', { class: 'after' }, 'Not available yet'), h('p', { class: 'soft' }, 'These need decoding software that this version does not include. They are listed so that nobody waits for them.'),
        h('div', { class: 'grid' }, missing.map((c) => card({}, h('header', {}, h('h3', {}, later[c.class][0]), badge('', 'Later')), h('p', { class: 'soft' }, later[c.class][1]))))]),
  };
}
