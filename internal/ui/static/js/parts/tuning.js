// Full control of one scan, for people who know what the settings do. It exists only while
// advanced controls are on. The station checks every request again by itself.
import { h, icon, region, swap } from '../lib/dom.js';
import { bytes, hertz, span, when } from '../lib/format.js';
import { get, replace } from '../lib/api.js';
import { can, isOwner, mayScan, mayWork, refresh, state } from '../lib/store.js';
import { gainWords, onRadio, outOfReach } from '../lib/radios.js';
import { intention } from '../lib/scan.js';
import { alarm, block, ask, badge, button, choice, facts, note, toggle } from './fields.js';
import { radioField } from './radios.js';

const rates = [2, 4, 8, 10, 20];
const widths = [10_000, 25_000, 50_000, 100_000, 1_000_000];

export function blocked() {
  if (!mayScan()) return 'This login cannot request scans.';
  if (state.station.hold) return 'The emergency stop is in force.';
  if (!mayWork()) return 'No receiver is available.';
  return '';
}

const refused = () => blocked() || (!state.config?.policy.allow_manual_overrides && !isOwner() ? 'This station does not allow manual settings: policy.allow_manual_overrides is off.'
  : !can('override_rf_params') ? 'This login may not change radio settings.' : '');

export function tuning(recipe, { close, dirty: onDirty }) {
  const base = recipe.spectrum_sweep;
  const start = () => ({ ...base.gains, bin: base.bin_width_hz });
  let set = start();
  const scan = intention();
  const same = () => JSON.stringify(set) === JSON.stringify(start());
  const applied = h('div', { 'data-testid': 'applied' });
  const impact = h('div', { class: 'note', 'data-testid': 'impact' });
  const body = h('div', { class: 'group' });
  let asked = 0;

  function changed() {
    onDirty(!same());
    foot.update();
  }

  async function estimate() {
    const mine = ++asked;
    try {
      const e = await get(`/v1/profiles/${recipe.id}/estimate`, { bin_width_hz: set.bin, ...onRadio() });
      if (mine !== asked) return;
      const late = e.next_duty?.delayed_by_ms;
      swap(impact, icon('info'), h('div', {}, h('strong', {}, `Uses the receiver for about ${span(e.duration_ms)} · spectrum of ${bytes(e.spectrum_bytes)}`),
        h('p', {}, `${e.bin_count.toLocaleString('en-US')} bins of ${hertz(e.bin_width_hz)}. ${e.duration_basis === 'measured' ? 'Time from the last such scan.' : 'Time is calculated, not measured.'}`),
        h('p', {}, e.receiver_busy ? 'The receiver is busy now, so this would wait. ' : '', !e.next_duty ? 'No standing duty is affected.'
          : late ? `Standing duty ${e.next_duty.duty_id} would start ${span(late)} late.` : `Ends before standing duty ${e.next_duty.duty_id} at ${when(e.next_duty.due_at, true)}.`)));
    } catch (err) {
      if (mine === asked) swap(impact, alarm(err.message));
    }
  }

  function slider(label, key, max, step, help) {
    const out = h('output', {}, `${set[key]} dB`);
    const id = `tune-${key}`;
    const input = h('input', { type: 'range', id, min: 0, max, step, 'data-control': key, oninput: () => { set[key] = Number(input.value); out.textContent = `${set[key]} dB`; changed(); } });
    input.value = set[key];
    return h('div', { class: 'slider' }, h('div', {}, h('label', { for: id }, label), out), input, h('div', { class: 'dim small' }, h('span', {}, `0 to ${max} dB, steps of ${step}`)), h('p', { class: 'dim small' }, help));
  }

  function draw() {
    const warning = h('div', {});
    const showWarning = () => swap(warning, set.amp_enabled && note('Risk of overload', 'Strong FM transmitters nearby can overload the receiver and create signals that are not there. Use it only for weak signals.', 'warn', 'warn'));
    const bias = toggle('Bias-tee (antenna power)', set.bias_tee_enabled, (on) => { set.bias_tee_enabled = on; bias.setAttribute('aria-checked', String(on)); changed(); }, { hidden: true, 'data-control': 'bias_tee', disabled: !set.bias_tee_enabled });
    const amp = toggle('RF front-end amp', set.amp_enabled, (on) => { set.amp_enabled = on; amp.setAttribute('aria-checked', String(on)); showWarning(); changed(); }, { hidden: true, 'data-control': 'amp' });
    const sure = h('input', { type: 'checkbox', checked: set.bias_tee_enabled, onchange: () => {
      bias.disabled = !sure.checked;
      if (!sure.checked) { set.bias_tee_enabled = false; bias.setAttribute('aria-checked', 'false'); changed(); }
    } });
    showWarning();
    swap(body, h('p', { class: 'label' }, 'Gain'),
      slider('IF / LNA gain', 'lna_gain_db', 40, 8, 'First amplifier stage. Raise it for weak signals.'),
      slider('Baseband / VGA gain', 'vga_gain_db', 62, 2, 'Second stage. Sets the level that is digitized.'),
      h('p', { class: 'label' }, 'Front end and antenna power'),
      h('div', { class: 'setting' }, h('span', {}, 'RF front-end amp ', h('span', { class: 'dim small' }, 'about +11 dB')), amp), warning,
      h('div', { class: 'setting' }, h('span', {}, 'Bias-tee (antenna power) ', h('span', { class: 'dim small' }, '3.3 V')), bias),
      h('label', { class: 'check small' }, sure, 'I checked that my antenna accepts 3.3 V. It can damage one that does not.'),
      h('p', { class: 'label' }, 'Sampling'), h('span', {}, 'Sample rate and filter'),
      choice('Sample rate', rates.map((r) => ({ value: r, label: `${r} MS/s`, disabled: r !== 20 })), 20, () => {}, { 'data-control': 'sample_rate' }),
      h('p', { class: 'dim small' }, 'A HackRF always sweeps at 20 MS/s behind a 15 MHz filter, and an RTL-SDR at 2.4 MS/s. There is no other setting. An RTL-SDR has one gain: the closest step to LNA plus VGA.'),
      h('span', {}, 'FFT bin width'),
      choice('FFT bin width', [...new Set([...widths, base.bin_width_hz])].sort((a, b) => a - b).map((w) => ({ value: w, label: hertz(w) })), set.bin, (w) => { set.bin = w; changed(); estimate(); }, { 'data-control': 'bin_width' }),
      impact);
    estimate();
  }

  async function run() {
    const { bin, ...gains } = set;
    // Any setting that is sent marks the scan as manual, so send only what differs.
    const own = JSON.stringify(gains) !== JSON.stringify(base.gains);
    await scan.run({ profile_id: recipe.id, start_within_seconds: 60, ...onRadio(), ...(own && { gain_overrides: gains }), ...(bin !== base.bin_width_hz && { bin_width_hz: bin }) }, async (step) => {
      swap(applied, h('p', { class: step.phase === 'refused' || step.phase === 'failed' ? 'alarm' : 'soft', role: 'status' }, step.text));
      if (step.phase !== 'succeeded') return;
      const o = await get(`/v1/observations/${step.job.observation_id}`);
      const g = o.applied_gains;
      swap(applied, note('Observation saved. Applied:', `${gainWords(g)}, amp ${g.amp_enabled ? 'on' : 'off'}, antenna power ${g.bias_tee_enabled ? 'on' : 'off'}. ${g.tuner_gain_db === undefined ? 'The HackRF cannot report gains back, so this is what the station set.' : 'The tuner took its closest step to LNA plus VGA.'}`, 'good', 'check'),
        h('a', { href: `#/record/${o.id}` }, 'Open the record'));
    });
  }

  const save = () => ask('Save as custom recipe', 'Recipe name', 'Save recipe', async (name) => {
    const { bin, ...gains } = set;
    const id = `my_${name.toLowerCase().replace(/[^a-z0-9]+/g, '_').replace(/^_|_$/g, '')}`.slice(0, 63);
    if (state.profiles.some((p) => p.id === id)) throw new Error('A recipe with this name exists already.');
    await replace(`/v1/admin/profiles/${id}`, {
      title: name, class: 'spectrum_sweep', max_duration_seconds: recipe.max_duration_seconds,
      spectrum_sweep: { ...base, bin_width_hz: bin, gains },
    });
    await refresh();
    swap(applied, note('Recipe saved', `“${name}” is now under Recipes. No standing duty uses it until you schedule it.`, 'good', 'check'));
  });

  const foot = region({ class: 'group' }, () => [refused() || outOfReach(recipe), can('manage'), same()], () => [
    (refused() || outOfReach(recipe)) && note('', refused() || outOfReach(recipe), 'warn', 'lock'),
    h('div', { class: 'actions' }, button('Run one-off scan', run, { tone: 'primary', mark: 'play', disabled: Boolean(refused() || outOfReach(recipe)) }),
      can('manage') && button('Save as custom recipe', save), button('Reset', () => { set = start(); draw(); changed(); }, { disabled: same() })),
  ]);
  draw();
  const el = h('section', { ...block('act', 'For one scan'), class: 'card drawer stack', 'data-testid': 'tuning', 'aria-label': 'Advanced hardware tuning' },
    h('header', {}, h('div', {}, h('h2', {}, 'Advanced Hardware Tuning'), h('p', { class: 'dim small' }, `One scan of ${recipe.title || recipe.id}. Its recipe stays as it is.`)), button('Close', close, { tone: 'quiet' })),
    facts([['Manual settings', refused() ? badge('warn', 'Not allowed now') : badge('good', 'Allowed')]]), radioField(() => { estimate(); foot.update(); }), body, foot, applied);
  return { el, dirty: () => !same(), update: () => foot.update(), close: () => { asked++; } };
}
