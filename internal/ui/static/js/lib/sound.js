// Plays live sound as it arrives. A browser starts sound only after a click on the page.

let ctx = null;
let gain = null;
let next = 0; // When the last piece ends.
let level = 0.8;
let part = 1; // Of the level, while a voice speaks: see hush.js.
let wanted = false; // Suspending takes a moment, and what follows must not wait for it.
let changed = () => {};

// A little is kept in hand, so that an uneven network does not make gaps.
const LEAD = 0.25;
const MOST = 1.5;

export const speaker = {
  // on must be called from a click.
  on() {
    if (!ctx) {
      ctx = new AudioContext();
      ctx.onstatechange = () => changed(); // Also when a phone call takes the sound away.
      gain = new GainNode(ctx, { gain: level * part });
      gain.connect(ctx.destination);
    }
    wanted = true;
    return ctx.resume();
  },
  off() { next = 0; wanted = false; changed(); return ctx?.suspend(); },
  playing: () => wanted && ctx?.state === 'running',
  onchange(f) { changed = f; },
  // unlock makes sound possible later, after a click, and plays none.
  unlock() {
    const before = wanted;
    speaker.on().catch(() => {});
    wanted = before;
  },
  // blocked is whether the browser waits for a click, although someone wanted sound.
  blocked: () => wanted && ctx?.state !== 'running',
  volume: () => level,
  setVolume(v) {
    level = v;
    if (gain) gain.gain.value = v * part;
  },
  part: () => part,
  behind(p) {
    part = p;
    gain?.gain.setTargetAtTime(level * p, ctx.currentTime, 0.05);
  },
  // play takes 16-bit mono samples, in base64.
  play(data, rate) {
    if (!speaker.playing()) return;
    const raw = Uint8Array.from(atob(data), (c) => c.charCodeAt(0));
    const pcm = new DataView(raw.buffer);
    const buffer = ctx.createBuffer(1, raw.length / 2, rate);
    const out = buffer.getChannelData(0);
    for (let i = 0; i < out.length; i++) out[i] = pcm.getInt16(2 * i, true) / 32768;
    const now = ctx.currentTime;
    if (next < now) next = now + LEAD;
    if (next > now + MOST) return; // Rather a short gap than sound that falls ever further behind.
    const node = new AudioBufferSourceNode(ctx, { buffer });
    node.connect(gain);
    node.start(next);
    next += buffer.duration;
  },
};
