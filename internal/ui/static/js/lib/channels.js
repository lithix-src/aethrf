// Which television channels a spectrum on the page shows. What arrives here over time is in known.js.
import { tvChannel } from './bands.js';
import { hzOf, quantile } from './spectra.js';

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
