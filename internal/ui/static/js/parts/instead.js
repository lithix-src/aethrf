// A live view of a band shows levels. Where the band carries television or photos, this offers
// the picture itself, above the levels. Only its buttons use the receiver.
import { h, region } from '../lib/dom.js';
import { bandAt, tvChannel } from '../lib/bands.js';
import { live } from '../lib/live.js';
import { hzOf, quantile, stopHz } from '../lib/spectra.js';
import { profile } from '../lib/store.js';
import { card } from './fields.js';
import { lookButton } from './pictures.js';
import { blockedWatching, screenTuner, watchButton } from './screen.js';

const SPACE = [145_800_000, 437_550_000];
const MOST = 8;
const ABOVE = 6; // dB over the noise. A channel is a flat block, so its middle level counts, and not one peak in it.

// channelsIn returns the middles of the television channels that stand out, strongest first.
function channelsIn(frame) {
  const noise = quantile([...frame.levels], 0.1);
  const all = new Map();
  frame.levels.forEach((v, i) => {
    const hz = hzOf(frame, i);
    const at = tvChannel(hz)?.middle;
    if (at && Math.abs(hz - at) < 2.5e6) all.set(at, [...(all.get(at) || []), v]);
  });
  return [...all].map(([at, levels]) => [at, quantile(levels, 0.5)]).filter(([, level]) => level > noise + ABOVE).sort((a, b) => b[1] - a[1]).map(([at]) => at);
}

export function instead() {
  const seen = new Set(); // It only grows, so that a button is still there when someone presses it.
  let job = '';
  let looked = 0;
  const covers = (hz) => live.frame && hz >= live.frame.startHz && hz < stopHz(live.frame);
  const television = () => Boolean(live.frame) && bandAt((live.frame.startHz + stopHz(live.frame)) / 2).type === 'tv_broadcast';

  function look() {
    if (job !== live.job?.id) { job = live.job?.id; seen.clear(); looked = 0; }
    if (!live.frame || Date.now() - looked < 2000) return;
    looked = Date.now();
    for (const hz of channelsIn(live.frame)) if (seen.size < MOST) seen.add(hz);
  }

  const el = region({}, () => [job, [...seen], television(), SPACE.filter(covers), blockedWatching()], () => {
    if (!profile(live.job?.profile_id)?.spectrum_sweep) return null;
    const space = SPACE.filter(covers);
    const tv = television() || seen.size > 0;
    if (!tv && !space.length) return null;
    return card({ 'data-testid': 'instead' }, h('h2', {}, tv ? 'Watch a channel' : 'Look for photos from space'),
      h('p', { class: 'soft' }, 'This view shows how strong the signals are, and not what is in them. These buttons end it, and show the picture itself.'),
      tv && !blockedWatching() && (seen.size ? h('div', { class: 'actions' }, [...seen].map((hz, i) => watchButton(hz, undefined, i ? '' : 'primary'))) : h('p', { class: 'soft small' }, 'No channel stands out here yet. You can still try one by its number.')),
      tv && screenTuner([]), space.length > 0 && h('div', { class: 'actions' }, space.map((hz) => lookButton(hz, '', ''))));
  });
  const drawn = el.update;
  el.update = () => { look(); drawn(); };
  return el;
}
