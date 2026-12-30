// Which television channels arrive here, from the records of the station. Reading them never
// uses the receiver.
import { get } from './api.js';
import { tvChannel } from './bands.js';
import { hzOf, quantile, spectrumOf } from './spectra.js';
import { viewer } from './store.js';

const DAYS = 14;
const LEAST = 12; // dB above the noise. Below about 15 nothing can be read, and a scan is not exact.
const ABOVE = 6; // dB over the noise. A channel is a flat block, so its middle level counts, and not one peak in it.

// channelsIn returns the middles of the television channels that fill their 6 MHz in a
// spectrum, strongest first. A lone line in a channel is no station.
export function channelsIn(frame) {
  const noise = quantile([...frame.levels], 0.1);
  const all = new Map();
  frame.levels.forEach((v, i) => {
    const hz = hzOf(frame, i);
    const at = tvChannel(hz)?.middle;
    if (at && Math.abs(hz - at) < 2.5e6) all.set(at, [...(all.get(at) || []), v]);
  });
  return [...all].map(([at, levels]) => [at, quantile(levels, 0.5)]).filter(([, level]) => level > noise + ABOVE).sort((a, b) => b[1] - a[1]).map(([at]) => at);
}

// knownChannels returns the middles of the channels that arrived before: first those that were
// read, then the strong ones of all scans. One that could not be read the last time is left out.
export async function knownChannels(most = 12) {
  const from = new Date(Date.now() - DAYS * 86_400_000).toISOString();
  const [scans, watched] = await Promise.all([
    get('/v1/observations', { signal_type: 'tv_broadcast', from, limit: 100 }),
    viewer() ? get('/v1/observations', { profile_id: viewer().id, from, limit: 100 }) : { observations: [] },
  ]);
  const read = new Map(); // Newest first, so the first one counts.
  for (const { television: tv } of watched.observations) if (tv && !read.has(tv.frequency_hz)) read.set(tv.frequency_hz, tv.received);
  const level = new Map();
  for (const o of scans.observations) {
    if (o.television) continue;
    for (const s of o.signals || []) {
      const at = s.type === 'tv_broadcast' && tvChannel(s.frequency_hz)?.middle;
      if (at && !read.has(at) && s.above_noise_db >= LEAST && !(level.get(at)?.db >= s.above_noise_db)) level.set(at, { at, db: s.above_noise_db, o });
    }
  }
  const good = [...read].filter(([, received]) => received).map(([at]) => at);
  const strong = [...level.values()].sort((a, b) => b.db - a.db).slice(0, most);
  const blocks = await Promise.all(strong.map(async ({ at, o }) => { const frame = await spectrumOf(o); return !frame || channelsIn(frame).includes(at); }));
  return [...good, ...strong.filter((_, i) => blocks[i]).map(({ at }) => at)].slice(0, most);
}
