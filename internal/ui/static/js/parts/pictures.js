// Pictures from the space station: the one that arrives now, those of a record, and the
// buttons that look for them. Only those buttons use the receiver.
import { h, region, swap, ticking } from '../lib/dom.js';
import { album } from '../lib/album.js';
import { blob } from '../lib/api.js';
import { picturesAt } from '../lib/bands.js';
import { bytes, plural, span, when } from '../lib/format.js';
import { going, live, picturing, start } from '../lib/live.js';
import { onRadio, radioName, several } from '../lib/radios.js';
import { mayUse, now, profile, state } from '../lib/store.js';
import { alarm, badge, button, card, note } from './fields.js';
import { blockedLive, starting } from './golive.js';

const NOW_USED = 437_550_000; // All events of 2026 were here.
const mhz = (hz) => `${hz / 1e6} MHz`;
const recipeAt = (hz) => state.finds.map((e) => e.decoder).find((d) => d?.iss_sstv?.frequency_hz === hz);

const outside = (href, text) => h('a', { href, target: '_blank', rel: 'noopener noreferrer' }, text);
export const passes = () => h('p', { class: 'soft' }, 'The space station sends pictures only on a few announced days, and arrives only while it is above your horizon, for about 10 minutes at a time. This station does not know when that is. Look up the ',
  outside('https://www.ariss.org/upcoming-sstv-events.html', 'announced days'), ' and ', outside('https://www.heavens-above.com/', 'when it passes your place'), ', and start a few minutes before.');

function blocked(hz) {
  const recipe = recipeAt(hz);
  if (!recipe) return 'No radio of this station can receive these pictures now. It takes a HackRF or an RTL-SDR, and the newest container of the station.';
  if (!mayUse(recipe)) return 'This login may not look for these pictures. The owner can allow it the finder.';
  return blockedLive(recipe);
}

export function lookButton(near, text, tone = 'primary') {
  const hz = picturesAt(near) || NOW_USED;
  return starting(text || `Look live on ${mhz(hz)}`, () => blocked(hz), () => {
    start({ profile_id: recipeAt(hz).id, ...onRadio() });
    if (!location.hash.startsWith('#/look')) location.hash = '#/live';
  }, { tone, mark: 'picture' });
}

export const pictureChooser = () => h('div', { class: 'stack', 'data-testid': 'picture-chooser' }, passes(),
  blocked(NOW_USED) ? h('p', { class: 'soft small' }, blocked(NOW_USED)) : h('div', { class: 'actions' }, lookButton(NOW_USED, '', 'primary'), lookButton(145_800_000, '', '')),
  h('p', { class: 'dim small' }, 'In 2026 all pictures came on 437.55 MHz, and before that on 145.8 MHz. Only pictures are shown. The voices of the astronauts and of radio amateurs stay closed.'));

// missing says what did not arrive.
const missing = (p) => (p.start_missed ? 'It had begun before it was received, so its top is missing. ' : '') + (p.lines_received < p.height ? `${p.lines_received} of ${p.height} lines arrived. The others stay empty.` : '');

function one(p) {
  const problem = h('div', {});
  const name = `Picture ${p.number} from the space station, received ${when(p.started_at, true)}`;
  const frame = h('div', { class: 'shot', vars: { 'aspect-ratio': `${p.width} / ${p.height}` } });
  let url = '';
  const file = blob(`/v1/pictures/${p.id}/file`).then((data) => {
    url = URL.createObjectURL(data);
    const img = h('img', { src: url, alt: name, width: p.width, height: p.height });
    // Once it is drawn the page needs the file no more, except to save it.
    swap(frame, img);
    return data;
  });
  file.catch((err) => swap(problem, alarm(err.message)));
  const save = button('Save', async () => {
    try {
      const mine = URL.createObjectURL(await file);
      h('a', { href: mine, download: `${p.id}.png` }).click();
      setTimeout(() => URL.revokeObjectURL(mine), 60_000);
    } catch { /* It says so already. */ }
  }, { mark: 'down', tone: 'small', title: 'Save as a PNG file' });
  return h('figure', { 'data-testid': 'picture' }, frame, h('figcaption', { class: 'setting' }, h('div', {}, h('strong', {}, `Picture ${p.number}`), h('p', { class: 'soft small' }, `${when(p.started_at, true)} · ${p.mode} · ${mhz(p.frequency_hz)} · ${bytes(p.bytes)}`),
    missing(p) && h('p', { class: 'soft small' }, missing(p))), save), problem);
}

// gallery shows the pictures of a record. Without a list nobody looked for any.
export function gallery(list) {
  if (!list) return null;
  if (!list.length) return note('No picture came', 'That does not mean that none was sent. The space station sends them only on announced days, and has to be above the horizon.', '', 'info');
  return h('div', { class: 'gallery', 'data-testid': 'gallery' }, list.map(one));
}

// livePictures returns an element with update(), which the page calls when the session changed.
export function livePictures() {
  const status = () => live.status;
  const newest = () => album.all()[0];
  const head = region({}, () => [live.job?.receiver_id, live.phase, status()?.frequency_hz, status()?.station_heard, status()?.pictures, newest()?.about.done], () => h('div', { class: 'setting' },
    h('div', {}, h('p', { class: 'label' }, ['Space station', status()?.frequency_hz && mhz(status().frequency_hz), several() && live.job?.receiver_id && radioName(live.job.receiver_id)].filter(Boolean).join(' · ')),
      h('p', { class: 'big' }, !newest() ? 'No picture yet' : newest().about.done ? plural(status()?.pictures || 1, 'picture') : `Receiving picture ${newest().about.number}`)),
    status()?.station_heard ? badge('good', 'Something is being sent') : badge('', 'Nothing on the air')));
  const frame = h('div', { class: 'shot' });
  // The place of the picture is there from the first moment, and says why it is empty.
  const at = () => mhz(status()?.frequency_hz || profile(live.job?.profile_id)?.iss_sstv?.frequency_hz || NOW_USED);
  const empty = region({}, () => [Boolean(newest()), live.phase === 'on', status()?.station_heard, at()], () => !newest() && h('div', { class: 'blank shot', role: 'status', 'data-testid': 'no-picture' },
    h('strong', {}, live.phase !== 'on' ? 'Waiting for the receiver' : status()?.station_heard ? `Something is being sent on ${at()}, but no picture yet` : `Nothing is being sent on ${at()} right now`),
    h('p', {}, 'A picture appears here line by line as soon as one arrives. One takes between 36 seconds and 3 minutes.'), passes()));
  const progress = region({}, () => newest() && JSON.stringify(newest().about), () => {
    const p = newest()?.about;
    if (!p) return null;
    return h('p', { class: 'soft small', 'data-testid': 'progress' }, `${p.mode} · since ${when(p.started_at, true)} · ${p.done ? missing(p) || 'All of it arrived.' : `${p.lines_received} of ${p.height} lines`}`);
  });
  const earlier = region({ class: 'gallery small' }, () => album.all().map((s) => s.about.number), () => album.all().slice(1).map((s) => h('figure', {}, h('div', { class: 'shot' }, s.canvas), h('figcaption', { class: 'dim small' }, `Picture ${s.about.number}`))));
  const time = region({ class: 'onair' }, () => [live.phase, status()?.started_at], () => {
    const from = Date.parse(status()?.started_at);
    return [h('span', { class: `dot ${live.phase === 'on' ? 'busy' : 'fault'}` }), h('strong', {}, 'Live'), Boolean(from) && ticking(() => span(now() - from), { class: 'mono dim' })];
  });
  const whole = card({ is: ['heard', 'On the air'], 'data-testid': 'live-pictures' }, head, frame, empty, progress, time, earlier, h('p', { class: 'dim small' }, 'Keep this page open: the station stops looking soon after nobody watches. Every picture is kept in the record when you press Stop, also one that is only half there.'));
  const el = region({}, () => going() && picturing(), () => (going() && picturing() ? whole : null));
  const drawn = el.update;
  el.update = () => {
    drawn();
    if (!going() || !picturing()) return;
    for (const part of [head, empty, progress, earlier, time]) part.update();
    const shot = newest();
    frame.hidden = !shot;
    if (shot && shot.canvas.parentNode !== frame) swap(frame, shot.canvas);
    if (shot) Object.assign(shot.canvas, { ariaLabel: `Picture ${shot.about.number} as it arrives` }).setAttribute('role', 'img');
  };
  el.update();
  return el;
}
