// Makes room for a voice: whatever plays on this page is silent while someone speaks, and in the
// background or silent while the station does. It goes on by itself, and comes back as it was.
import { speaker } from './sound.js';
import { tube } from './tube.js';

const BEHIND = 0.15; // Of its volume, for live sound behind the voice of the station.
const muted = new Set();
let now = '';

const mute = (el) => { if (!el.muted) { el.muted = true; muted.add(el); } };
// What starts meanwhile, such as the station that was asked for.
document.addEventListener('play', (e) => { if (now) mute(e.target); }, true);

// hush takes 'mic', 'voice' or nothing.
export function hush(why) {
  now = why;
  speaker.behind(why === 'mic' ? 0 : why ? BEHIND : 1);
  if (why) [tube.el, ...document.querySelectorAll('audio, video')].forEach(mute);
  else { muted.forEach((el) => { el.muted = false; }); muted.clear(); }
}
