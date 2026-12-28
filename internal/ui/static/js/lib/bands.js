// Says what a frequency is normally used for. The words come from the station's own table,
// so that the page, the API and the documentation agree. A band never says what a signal
// is, only what is likely.
import { extent, plural, span } from './format.js';
import { state } from './store.js';

const unknown = { type: 'unknown', pattern: 'varies', title: 'Unknown', about: 'The station’s table has no entry for this frequency.', playable: false };

export const bandAt = (hz) => state.plan.bands.find((b) => hz >= b.from_hz && hz < b.to_hz) || unknown;

const share = (b, low, high) => Math.min(high, b.to_hz) - Math.max(low, b.from_hz);

// bandsIn lists the bands of a range, the one that fills most of it first.
export const bandsIn = (low, high) => state.plan.bands.filter((b) => share(b, low, high) > 0).sort((a, b) => share(b, low, high) - share(a, low, high));

const typed = (type) => state.plan.types.find((t) => t.type === type);
export const typeTitle = (type) => typed(type)?.title || 'Unknown';
export const outputs = {
  audio: 'The station can play it.', video: 'The station can show it.', messages: 'The station can read its messages if it has a decoder for them. The finder says so.', decoder_planned: 'Its messages cannot be read yet. A later version is planned to.', levels_only: 'The station shows when and how strongly it is there, and nothing of its content.',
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

// tvChannel returns the television channel at a frequency and its middle, or null.
export function tvChannel(hz) {
  if (bandAt(hz).type !== 'tv_broadcast') return null;
  const [first, from] = [[2, 54e6], [5, 76e6], [7, 174e6], [14, 470e6]].findLast(([, low]) => hz >= low);
  const n = Math.floor((hz - from) / 6e6);
  if (first === 2 && n > 2) return null; // 72 to 76 MHz is for others.
  return { number: first + n, middle: from + 6e6 * n + 3e6 };
}

export const guideTo = (type) => typed(type) || typed('unknown');

export const patterns = { steady: 'Signals here are on the air all the time.', bursts: 'Signals here come in short bursts. One scan often misses them.', passes: 'Signals here appear for some minutes, a few times a day.', varies: 'Signals here come and go without a pattern.' };

// reads says which kind of message a recipe reads, by the name that the API uses for it, and
// reading returns its settings, also those of a recipe that looks for pictures.
export const reads = (profile) => (profile?.aviation_adsb ? 'aircraft' : profile?.maritime_ais ? 'ships' : profile?.ism_sensors ? 'devices' : '');
export const reading = (profile) => profile?.aviation_adsb || profile?.maritime_ais || profile?.ism_sensors || profile?.iss_sstv;
// readers says who sends these messages, in words.
export const readers = (profile) => ({ devices: 'sensors and remotes' }[reads(profile)] || reads(profile));

// known leaves out the classes that this page cannot show.
export const known = (profile) => Boolean(profile.spectrum_sweep || profile.broadcast_audio || profile.broadcast_tv || profile.iss_sstv || reads(profile));

export function describe(profile) {
  const { spectrum_sweep: sweep, broadcast_audio: audio } = profile;
  const said = { aircraft: 'who they are, where, how high and how fast', ships: 'who they are, where, how fast and where to', devices: 'what the sensors measure, and which remotes were pressed, without their codes' }[reads(profile)];
  if (said) return `Reads what ${readers(profile)} say about themselves on ${extent(profile)}, for ${span(reading(profile).seconds * 1000)}: ${said}.`;
  if (audio) return `Listens to one public broadcast, now set to ${extent(profile)}, and keeps up to ${plural(audio.seconds, 'second')} of sound.`;
  if (profile.broadcast_tv) return `Shows one television channel, now ${tvChannel(profile.broadcast_tv.frequency_hz)?.number}, and keeps up to ${plural(profile.broadcast_tv.seconds, 'second')} of video.`;
  if (profile.iss_sstv) return `Looks for pictures that the space station sends on ${extent(profile)}, for ${span(profile.iss_sstv.seconds * 1000)}. Its sound, and everything else there, stays closed.`;
  if (!sweep) return 'A kind of measurement this page cannot describe.';
  const [most] = bandsIn(sweep.start_hz, sweep.stop_hz);
  const what = most ? `Measures signal strength across ${extent(profile)}, mostly used for: ${most.title}. ${most.about}` : `Measures signal strength from ${extent(profile)}.`;
  return sweep.sweeps > 1 ? `${what} Repeats ${sweep.sweeps} times for a steadier reading.` : what;
}

// picturesAt says whether the space station sends pictures at a frequency, and which it is.
export const picturesAt = (hz) => [437_550_000, 145_800_000].find((at) => Math.abs(hz - at) <= 15_000) || 0;

export const later = {
  narrowband_iq: ['Raw signal snapshot', 'Short recordings for detailed offline inspection.'],
  maritime_ais: ['Ship tracking', 'Reads ship positions from AIS radio messages, such as ferries on Puget Sound.'],
  ism_sensors: ['Sensors and remotes', 'Reads nearby wireless sensors, and which remotes were pressed.'],
  iss_sstv: ['Pictures from space', 'Shows pictures that the International Space Station sends on a few days a year.'],
  aviation_adsb: ['Aircraft tracking', 'Reads aircraft positions at 1090 MHz.'],
};
