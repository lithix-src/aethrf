// Says what a frequency is normally used for. The words come from the station's own table,
// so that the page, the API and the documentation agree. A band never says what a signal
// is, only what is likely.
import { extent, plural } from './format.js';
import { state } from './store.js';

const unknown = { type: 'unknown', pattern: 'varies', title: 'Unknown', about: 'The station’s table has no entry for this frequency.', playable: false };

export const bandAt = (hz) => state.plan.bands.find((b) => hz >= b.from_hz && hz < b.to_hz) || unknown;

const share = (b, low, high) => Math.min(high, b.to_hz) - Math.max(low, b.from_hz);

// bandsIn lists the bands of a range, the one that fills most of it first.
export const bandsIn = (low, high) => state.plan.bands.filter((b) => share(b, low, high) > 0).sort((a, b) => share(b, low, high) - share(a, low, high));

const typed = (type) => state.plan.types.find((t) => t.type === type);
export const typeTitle = (type) => typed(type)?.title || 'Unknown';
export const outputs = {
  audio: 'The station can play it.', messages: 'On 1090 MHz the station can read its messages.', decoder_planned: 'Its messages cannot be read yet. A later version is planned to.', levels_only: 'The station shows when and how strongly it is there, and nothing of its content.',
};
export const outputOf = (type) => outputs[typed(type)?.output] || outputs.levels_only;

// soundOf says whether a type can be played, and if not, why.
export const soundOf = (type) => (typed(type) || typed('unknown'))?.sound || '';

// channel returns the station that a peak in a public broadcast band belongs to, or 0. FM
// stations in the Americas are on odd tenths, so a peak between two is taken as one.
export function channel(hz) {
  const { playable, type } = bandAt(hz);
  if (!playable) return 0;
  if (type === 'weather_radio') return Math.min(162_550_000, Math.max(162_400_000, Math.round(hz / 25_000) * 25_000));
  const tenth = Math.round(hz / 1e5) * 1e5;
  if ((tenth / 1e5) % 2 === 1 || Math.abs(hz - tenth) <= 20_000) return tenth;
  return tenth + (hz > tenth ? 1e5 : -1e5);
}

export const guideTo = (type) => typed(type) || typed('unknown');

export const patterns = { steady: 'Signals here are on the air all the time.', bursts: 'Signals here come in short bursts. One scan often misses them.', passes: 'Signals here appear for some minutes, a few times a day.', varies: 'Signals here come and go without a pattern.' };

// known leaves out the classes that this page cannot show.
export const known = (profile) => Boolean(profile.spectrum_sweep || profile.broadcast_audio || profile.aviation_adsb);

export function describe(profile) {
  const { spectrum_sweep: sweep, broadcast_audio: audio, aviation_adsb: adsb } = profile;
  if (adsb) return `Reads what aircraft say about themselves on 1090 MHz, for ${plural(adsb.seconds, 'second')}: who they are, where, how high and how fast.`;
  if (audio) return `Listens to one public broadcast, now set to ${extent(profile)}, and keeps up to ${plural(audio.seconds, 'second')} of sound.`;
  if (!sweep) return 'A kind of measurement this page cannot describe.';
  const [most] = bandsIn(sweep.start_hz, sweep.stop_hz);
  const what = most ? `Measures signal strength across ${extent(profile)}, mostly used for: ${most.title}. ${most.about}` : `Measures signal strength from ${extent(profile)}.`;
  return sweep.sweeps > 1 ? `${what} Repeats ${sweep.sweeps} times for a steadier reading.` : what;
}

export const later = {
  narrowband_iq: ['Raw signal snapshot', 'Short recordings for detailed offline inspection.'],
  maritime_ais: ['Ship tracking', 'Reads ship positions from AIS radio messages, such as ferries on Puget Sound.'],
  ism_sensors: ['Sensor readings', 'Reads values from nearby wireless weather stations and sensors.'],
  aviation_adsb: ['Aircraft tracking', 'Reads aircraft positions at 1090 MHz.'],
};
