// One thing plays at a time, as on every phone and computer. Whatever plays also says what
// it is to the system, which shows it on a lock screen and obeys the buttons of a headset.
import { going, live, watch } from './live.js';
import { hertz } from './format.js';
import { speaker } from './sound.js';

const session = navigator.mediaSession;
const ACTIONS = ['play', 'pause', 'seekto', 'seekbackward', 'seekforward'];
let holder = null; // { play(), pause(), seek(seconds), at() }, of which a live sound has only two.
let said = '';

// inPlayer is what plays or was paused last, or null.
export const inPlayer = () => holder;

// plays says that `one` began. Whatever played before is paused.
export function plays(one) {
  if (holder !== one) {
    const before = holder;
    holder = one;
    before?.pause();
    // Live sound can be on before its first status says what it is, and then it holds nothing yet.
    if (one !== air && (speaker.playing() || speaker.blocked())) speaker.off();
    if (session) for (const name of ACTIONS) session.setActionHandler(name, act(one, name));
  }
  describe(one, true);
}

function act(one, name) {
  if (name === 'play') return () => one.play();
  if (name === 'pause') return () => one.pause();
  if (!one.seek) return null;
  return (to) => one.seek(name === 'seekto' ? to.seekTime : one.at() + (name === 'seekforward' ? 1 : -1) * (to.seekOffset || 10));
}

// describe tells the system what plays, and whether it is paused.
export function describe(one, playing) {
  if (holder !== one || !session) return;
  const { title, artist } = one.about();
  if (said !== `${title}|${artist}`) {
    said = `${title}|${artist}`;
    session.metadata = new MediaMetadata({ title, artist, album: 'AetherRF' });
  }
  session.playbackState = playing ? 'playing' : 'paused';
}

export function gone(one) {
  if (holder !== one) return;
  holder = null;
  said = '';
  if (!session) return;
  session.metadata = null;
  session.playbackState = 'none';
  for (const name of ACTIONS) session.setActionHandler(name, null);
}

// titled names a sound: the name that the station sends, or else its frequency.
export const titled = (hz, text) => text?.name || hertz(hz);

// televised names a program as its station does.
export const televised = (tv) => { const p = tv?.programs.find((one) => one.shown); return p && [p.channel, p.name].filter(Boolean).join(' '); };

// songOf is what the station says is on now, if it says it.
function songOf(text) {
  const one = text?.texts.toSorted((a, b) => Date.parse(b.last_received_at) - Date.parse(a.last_received_at))[0];
  return one && (one.title ? [one.title, one.artist].filter(Boolean).join(' by ') : one.text);
}

const air = {
  play: () => speaker.on(),
  pause: () => speaker.off(),
  about: () => ({ title: titled(live.status.frequency_hz, live.status.station_text), artist: songOf(live.status.station_text) || 'Live' }),
};

watch((what) => {
  if (what !== 'state') return;
  if (!going() || !live.status?.frequency_hz) gone(air);
  else if (speaker.playing()) plays(air);
  else describe(air, false);
});
