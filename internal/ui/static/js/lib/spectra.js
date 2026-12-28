// Loads stored spectra and works out what is typical. Missing bins stay missing: they are
// NaN here and a break in every line.
import { get, pages, Refused } from './api.js';

// A baseline from fewer sweeps would say more about chance than about the band.
export const ENOUGH = 12;

const single = new Map(); // Observations never change, so neither does this.

export function decode(raw) {
  const codes = Uint8Array.from(atob(raw.data), (c) => c.charCodeAt(0));
  const levels = Float32Array.from(codes, (code) => (code === 255 ? NaN : raw.offset_db + raw.scale_db * code));
  return { id: raw.observation_id, startHz: raw.start_hz, binHz: raw.bin_width_hz, levels };
}

const timed = (raw) => ({
  ...decode(raw), from: Date.parse(raw.started_at), to: Date.parse(raw.ended_at), gains: raw.applied_gains, source: raw.config_source,
});

// spectraOf returns up to `most` spectra of a recipe, oldest first.
export async function spectraOf(profileID, { from, to, radio, most = 200 }) {
  const query = { profile_id: profileID, receiver_id: radio, from: from && new Date(from).toISOString(), to: to && new Date(to).toISOString(), limit: 200 };
  const { items, more } = await pages('/v1/spectra', query, 'spectra', most);
  // A live session is a mean over any length of time, so it would distort what is typical.
  return Object.assign(items.filter((raw) => raw.capture === 'scan').map(timed).reverse(), { more });
}

// spectrumOf returns one observation's spectrum, or null if there is none any more.
export async function spectrumOf(observation) {
  if (observation.spectrum_state !== 'available') return null;
  if (!single.has(observation.id)) {
    if (single.size > 200) single.clear();
    try {
      single.set(observation.id, decode(await get(`/v1/observations/${observation.id}/spectrum`)));
    } catch (err) {
      if (!(err instanceof Refused) || ![404, 410].includes(err.status)) throw err;
      return null;
    }
  }
  return single.get(observation.id);
}

const gainKey = (g) => [g.lna_gain_db, g.vga_gain_db, g.tuner_gain_db, g.amp_enabled, g.bias_tee_enabled].join();

// comparable says whether two spectra were measured alike.
export const comparable = (a, b) => a.startHz === b.startHz && a.binHz === b.binHz && a.levels.length === b.levels.length && gainKey(a.gains) === gainKey(b.gains);

// sameRange says whether two spectra can share a frequency axis, whatever their bins.
export const sameRange = (a, b) => a.startHz === b.startHz && Math.abs(stopHz(a) - stopHz(b)) < Math.max(a.binHz, b.binHz);

export function quantile(values, q) {
  const v = values.filter((x) => !Number.isNaN(x)).sort((a, b) => a - b);
  if (!v.length) return NaN;
  const at = (v.length - 1) * q;
  const low = Math.floor(at);
  return v[low] + (v[Math.ceil(at)] - v[low]) * (at - low);
}

// usual returns the median level of each bin, or null while there is too little to compare.
export function usual(spectra) {
  if (spectra.length < ENOUGH) return null;
  return Float32Array.from(spectra[0].levels, (_, i) => quantile(spectra.map((s) => s.levels[i]), 0.5));
}

export const hzOf = (spectrum, bin) => spectrum.startHz + (bin + 0.5) * spectrum.binHz;
export const stopHz = (spectrum) => spectrum.startHz + spectrum.levels.length * spectrum.binHz;

// levelAt is the strongest of the bin at a frequency and its two neighbors.
export function levelAt(spectrum, hz, levels = spectrum.levels) {
  const bin = Math.floor((hz - spectrum.startHz) / spectrum.binHz);
  if (bin < 0 || bin >= levels.length) return NaN;
  const near = [...levels.slice(Math.max(0, bin - 1), bin + 2)].filter((x) => !Number.isNaN(x));
  return near.length ? Math.max(...near) : NaN;
}

// bounds are the tens of dB that hold all levels.
export function bounds(...sets) {
  let low = Infinity;
  let high = -Infinity;
  for (const levels of sets) for (const v of levels || []) if (!Number.isNaN(v)) { low = Math.min(low, v); high = Math.max(high, v); }
  if (low > high) return [-100, 0];
  return [Math.floor((low - 2) / 10) * 10, Math.ceil((high + 4) / 10) * 10];
}

// strongest finds separate peaks that stand clearly above the noise, strongest first.
export function strongest(spectrum, most) {
  const { levels } = spectrum;
  const noise = quantile([...levels], 0.5);
  const apart = Math.max(2, Math.round(300_000 / spectrum.binHz));
  const order = [...levels.keys()].filter((i) => levels[i] > noise + 8).sort((a, b) => levels[b] - levels[a]);
  const out = [];
  for (const i of order) {
    if (out.length === most) break;
    if (out.some((p) => Math.abs(p.bin - i) <= apart)) continue;
    const near = [...levels.slice(Math.max(0, i - apart), i + apart + 1)];
    if (levels[i] >= Math.max(...near.filter((x) => !Number.isNaN(x)))) out.push({ bin: i, hz: center(spectrum, i), db: levels[i] });
  }
  return out;
}

// center weighs the bins around a peak, because a station is wider than one bin.
function center(spectrum, bin) {
  let sum = 0;
  let total = 0;
  for (let i = Math.max(0, bin - 2); i <= Math.min(spectrum.levels.length - 1, bin + 2); i++) {
    const db = spectrum.levels[i];
    if (Number.isNaN(db)) continue;
    const power = 10 ** (db / 10);
    sum += power * hzOf(spectrum, i);
    total += power;
  }
  return Math.round(sum / total);
}

// snap returns the peak nearest to where someone clicked, within a small reach.
export function snap(spectrum, hz) {
  const reach = Math.max(2, Math.round(spectrum.levels.length / 80));
  const at = Math.min(spectrum.levels.length - 1, Math.max(0, Math.floor((hz - spectrum.startHz) / spectrum.binHz)));
  let best = at;
  for (let i = Math.max(0, at - reach); i <= Math.min(spectrum.levels.length - 1, at + reach); i++) {
    if (Number.isNaN(spectrum.levels[best]) || spectrum.levels[i] > spectrum.levels[best]) best = i;
  }
  return { bin: best, hz: center(spectrum, best) || hzOf(spectrum, best), db: spectrum.levels[best] };
}

// notable finds what deserves the first look: the peak that differs most from its usual
// level, or the strongest one if none does.
export function notable(spectrum, typical) {
  const peaks = strongest(spectrum, 12);
  if (!typical) return peaks[0] || null;
  const off = (p) => Math.abs(p.db - levelAt(spectrum, p.hz, typical));
  const best = [...peaks].sort((a, b) => off(b) - off(a))[0];
  return best && off(best) >= 6 ? best : peaks[0] || null;
}
