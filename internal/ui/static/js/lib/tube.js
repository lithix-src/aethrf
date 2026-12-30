// Plays live television as it arrives: pieces of a video, each about a second long. There is
// one large picture for the whole page, so that it goes on while another screen is open, as sound
// does. Others beside it are small and silent. A browser starts sound only after a click on the page.
import { h } from './dom.js';
import { speaker } from './sound.js';

const Source = window.ManagedMediaSource || window.MediaSource; // The first one is what an iPhone has.

// It stays this far behind the newest picture, so that an uneven network does not make gaps.
const LEAD = 1.5;
const MOST = 5;
const KEPT = 30; // Seconds behind it that stay in memory.

function makeTube(label, testid) {
  const el = h('video', { playsinline: true, 'aria-label': label, 'data-testid': testid });
  el.disableRemotePlayback = true; // Without this an iPhone refuses such a source.
  let source = null;
  let buffer = null;
  let waiting = [];
  let wanted = false;
  let problem = '';
  const listeners = new Set();
  const changed = () => { for (const f of listeners) f(); };

  const end = () => (buffer?.buffered.length ? buffer.buffered.end(buffer.buffered.length - 1) : 0);
  const inHand = () => (end() ? end() - buffer.buffered.start(0) : 0);

  // catchUp moves to the newest picture if it fell behind, or if it did not start yet.
  function catchUp(now) {
    const last = end();
    if (!last) return;
    if (now || last - el.currentTime > MOST || el.currentTime < buffer.buffered.start(0)) el.currentTime = Math.max(buffer.buffered.start(buffer.buffered.length - 1), last - LEAD);
  }

  function next() {
    if (!buffer || buffer.updating || source.readyState !== 'open') return;
    const old = el.currentTime - KEPT;
    if (buffer.buffered.length && old > buffer.buffered.start(0) + KEPT) { buffer.remove(0, old); return; }
    if (!waiting.length) return;
    try { buffer.appendBuffer(waiting.shift()); } catch { waiting = []; /* It is full, or the video is over. */ }
  }

  async function start() {
    try { await el.play(); } catch (err) {
      if (err.name !== 'NotAllowedError' || el.muted) return;
      el.muted = true; // A picture without sound is allowed. One click turns it on.
      await el.play().catch(() => {});
    }
    changed();
  }

  function open(type) {
    release();
    waiting = [];
    problem = Source?.isTypeSupported(type) ? '' : 'This browser cannot play the video. A recent Chrome, Edge, Firefox or Safari can.';
    if (problem) { changed(); return; }
    source = new Source();
    const mine = source;
    el.src = URL.createObjectURL(mine);
    mine.addEventListener('sourceopen', () => {
      if (mine !== source || buffer) return;
      buffer = mine.addSourceBuffer(type);
      buffer.addEventListener('updateend', () => {
        if (mine !== source) return;
        if (wanted && !el.paused) catchUp(false);
        if (wanted && el.paused && inHand() >= LEAD) { catchUp(true); start(); }
        next();
      });
      next();
    });
  }

  function release() {
    if (!source) return;
    source = null;
    buffer = null;
    URL.revokeObjectURL(el.src);
    el.removeAttribute('src');
    el.load();
  }

  for (const event of ['play', 'pause', 'volumechange', 'playing']) el.addEventListener(event, () => changed());

  const player = {
    el,
    // on is best called from a click.
    on() { wanted = true; el.volume = speaker.volume(); catchUp(true); if (inHand() >= LEAD) start(); changed(); },
    off() { wanted = false; el.pause(); changed(); },
    // expect says that a video follows. It is called from the click that asks for it.
    expect() { wanted = true; el.muted = false; el.volume = speaker.volume(); },
    // unlock makes sound possible later, after a click. Safari wants that click on the video itself.
    unlock() { if (!source) { el.play().catch(() => {}); el.pause(); } },
    // quietly plays without sound, which needs no click.
    quietly() { wanted = true; el.muted = true; },
    playing: () => wanted && !el.paused,
    silent: () => el.muted,
    loud() { el.muted = false; changed(); },
    problem: () => problem,
    wants: () => wanted,
    watch(f) { listeners.add(f); },
    // take gets one message of a live session.
    take(message) {
      if (message.first) open(message.media_type);
      if (!source) return;
      waiting.push(Uint8Array.from(atob(message.data), (c) => c.charCodeAt(0)));
      if (waiting.length > 60) waiting.splice(1, 30); // Nobody plays it. The first one is always needed.
      next();
    },
    // stop forgets the video, and leaves it to whoever asked for the next one to play it.
    stop() { waiting = []; el.pause(); release(); },
    close() { wanted = false; waiting = []; el.pause(); release(); },
  };
  return player;
}

export const tube = makeTube('Live television', 'live-video');
export const smallTube = () => makeTube('Live television, without sound', 'small-video');
