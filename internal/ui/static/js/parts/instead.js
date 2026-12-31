// A live view of a band shows levels. Where the band carries television or photos, this offers
// the picture itself, above the levels. Only its buttons use the receiver.
import { h, region } from '../lib/dom.js';
import { bandAt } from '../lib/bands.js';
import { channelsIn } from '../lib/channels.js';
import { live } from '../lib/live.js';
import { stopHz } from '../lib/spectra.js';
import { profile } from '../lib/store.js';
import { card } from './fields.js';
import { lookButton } from './pictures.js';
import { anyTelevision, blockedWatching, watchButton, watchNote } from './screen.js';

const SPACE = [145_800_000, 437_550_000];
const MOST = 8;

export function instead() {
  const seen = new Set(); // It only grows, so that a button is still there when someone presses it.
  const any = anyTelevision(); // One, so that what someone types stays when a channel is found.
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
    return card({ is: 'act', 'data-testid': 'instead' }, h('h2', {}, tv ? 'Watch a channel' : 'Look for photos from space'),
      h('p', { class: 'soft' }, 'This view shows how strong the signals are, and not what is in them. These buttons end it, and show the picture itself.'),
      tv && !blockedWatching() && (seen.size ? h('div', { class: 'actions' }, [...seen].map((hz, i) => watchButton(hz, undefined, i ? '' : 'primary'))) : h('p', { class: 'soft small' }, 'No channel stands out here yet. You can still try one by its number.')),
      tv && [watchNote(), any], space.length > 0 && h('div', { class: 'actions' }, space.map((hz) => lookButton(hz, '', ''))));
  });
  const drawn = el.update;
  el.update = () => { look(); drawn(); };
  return el;
}
