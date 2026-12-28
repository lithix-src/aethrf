// Turns the station's numbers into words. Times are shown in the browser's time zone.

const pad = (n) => String(n).padStart(2, '0');

export function hertz(hz) {
  const [n, unit] = hz >= 1e9 ? [hz / 1e9, 'GHz'] : hz >= 1e6 ? [hz / 1e6, 'MHz'] : [hz / 1e3, 'kHz'];
  return `${Number(n.toFixed(unit === 'GHz' ? 3 : 2))} ${unit}`;
}

// megahertz is how operators name a frequency, to a tenth unless the bins are finer.
export const megahertz = (hz, binHz = 1e5) => (hz / 1e6).toFixed(binHz < 5e4 ? 2 : 1);

export function range(sweep) {
  const scale = sweep.start_hz >= 1e9 ? [1e9, 'GHz'] : [1e6, 'MHz'];
  return `${sweep.start_hz / scale[0]} – ${sweep.stop_hz / scale[0]} ${scale[1]}`;
}

// extent says what a recipe looks at: a range, one station, or the frequencies of a decoder.
export const extent = (recipe) => (recipe?.spectrum_sweep ? range(recipe.spectrum_sweep) : recipe?.broadcast_audio ? hertz(recipe.broadcast_audio.frequency_hz) : recipe?.broadcast_tv ? hertz(recipe.broadcast_tv.frequency_hz) : recipe?.iss_sstv ? hertz(recipe.iss_sstv.frequency_hz) : recipe?.aviation_adsb ? '1090 MHz' : recipe?.maritime_ais ? '161.975 and 162.025 MHz' : recipe?.ism_sensors ? hertz(recipe.ism_sensors.frequency_hz) : '');

export const signed = (n) => (n > 0 ? '+' : n < 0 ? '−' : '') + Math.abs(n);
export const db = (n) => (n === null || Number.isNaN(n) ? 'no data' : `${n < 0 ? '−' : ''}${Math.abs(Math.round(n))} dB`);
export const change = (n) => `${signed(Math.round(n))} dB`;

export function bytes(n) {
  if (n < 1000) return `${Math.round(n)} B`;
  if (n < 1e6) return `${Number((n / 1e3).toFixed(n < 1e4 ? 1 : 0))} KB`;
  if (n < 1e9) return `${Number((n / 1e6).toFixed(1))} MB`;
  return `${Number((n / 1e9).toFixed(1))} GB`;
}

// What the journal adds to each observation besides its spectrum: the record, its job,
// events and indexes. Measured on a journal of 300 observations; good enough to plan with.
const RECORD = 2500;
export const stored = (spectrumBytes) => spectrumBytes + RECORD;

export function clock(t, seconds = false) {
  const d = new Date(t);
  return `${pad(d.getHours())}:${pad(d.getMinutes())}${seconds ? `:${pad(d.getSeconds())}` : ''}`;
}

export function when(t, seconds = false) {
  const d = new Date(t);
  const today = new Date().toDateString() === d.toDateString();
  return today ? clock(t, seconds) : `${d.toLocaleDateString('en-US', { month: 'short', day: 'numeric' })}, ${clock(t, seconds)}`;
}

export const zone = () => new Date().toLocaleTimeString('en-US', { timeZoneName: 'short' }).split(' ').pop();

// span says how long, in the two largest units that matter.
export function span(ms) {
  const sec = Math.max(0, Math.round(ms / 1000));
  if (ms > 0 && ms < 950) return `${(ms / 1000).toFixed(1)} s`;
  if (sec < 60) return `${sec} s`;
  const units = [['d', 86400], ['h', 3600], ['min', 60], ['s', 1]];
  const i = units.findIndex(([, size]) => sec >= size);
  const [big, size] = units[i];
  const rest = Math.floor((sec % size) / units[i + 1][1]);
  return `${Math.floor(sec / size)} ${big}${rest && i < 2 ? ` ${rest} ${units[i + 1][0]}` : ''}`;
}

export function countdown(ms) {
  const sec = Math.max(0, Math.ceil(ms / 1000));
  return sec >= 3600 ? `${Math.floor(sec / 3600)}:${pad(Math.floor(sec / 60) % 60)}:${pad(sec % 60)}` : `${Math.floor(sec / 60)}:${pad(sec % 60)}`;
}

export const every = (seconds) => `every ${span(seconds * 1000).replace(/^1 (h|min|d)$/, (_, u) => ({ h: 'hour', min: 'minute', d: 'day' })[u])}`;
export const plural = (n, word) => `${n.toLocaleString('en-US')} ${word}${n === 1 ? '' : 's'}`;
export const tail = (serial) => (serial ? serial.slice(-8) : 'unknown');
