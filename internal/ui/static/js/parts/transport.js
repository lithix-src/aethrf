// The controls that everybody knows from other players: play and pause, a timeline and the
// volume. They work with any sound or picture that the browser can play.
import { h, icon, swap } from '../lib/dom.js';
import { speaker } from '../lib/sound.js';

// playtime writes seconds as a player does: 1:05.
export const playtime = (seconds) => `${Math.floor(seconds / 60)}:${String(Math.floor(seconds % 60)).padStart(2, '0')}`;

// playButton is round, and shows what a click does. on is whether it plays now.
export function playButton(click, { play, pause }) {
  const el = h('button', { type: 'button', class: 'round', onclick: click });
  el.show = (on) => {
    const name = on ? pause : play;
    if (el.title === name) return;
    el.title = name;
    el.setAttribute('aria-label', name);
    swap(el, icon(on ? 'pause' : 'play'));
  };
  el.show(false);
  return el;
}

export function volume(change) {
  const el = h('input', { type: 'range', min: 0, max: 100, 'aria-label': 'Volume', oninput: () => { speaker.setVolume(el.value / 100); change?.(speaker.volume()); } });
  el.value = speaker.volume() * 100;
  return h('label', { class: 'volume' }, icon('sound'), el);
}

// An iPhone leaves the volume to its own buttons, and ignores what a page sets.
const settable = () => { const probe = new Audio(); probe.volume = 0.5; return probe.volume === 0.5; };

// transport controls `media`, an audio or video element of a known length. toggle starts and
// stops it.
export function transport(media, seconds, toggle, ...more) {
  const main = playButton(toggle, { play: 'Play', pause: 'Pause' });
  const place = h('input', { type: 'range', min: 0, max: seconds, step: 0.1, 'aria-label': 'Position', oninput: () => { media.currentTime = Number(place.value); show(); } });
  place.value = 0;
  const time = h('span', { class: 'mono' });
  function show() {
    const at = media.ended ? 0 : Math.min(media.currentTime, seconds);
    place.value = at;
    place.setAttribute('aria-valuetext', `${playtime(at)} of ${playtime(seconds)}`);
    time.textContent = playtime(at);
    main.show(!media.paused && !media.ended);
  }
  for (const event of ['play', 'pause', 'ended', 'timeupdate', 'seeked']) media.addEventListener(event, show);
  show();
  media.volume = speaker.volume();
  return h('div', { class: 'transport' }, main, time, place, h('span', { class: 'mono dim' }, playtime(seconds)),
    h('div', { class: 'extra' }, settable() && volume((v) => { media.volume = v; }), more));
}
