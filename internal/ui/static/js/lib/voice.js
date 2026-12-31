// Talking with the station: what the microphone hears becomes a question, and the sentences of the
// answer become sound, all on the station's computer. One conversation for the whole page. Nothing
// here opens the microphone except a press. handsfree.js keeps it open.
import { blob, get, post, Refused } from './api.js';
import { hush } from './hush.js';
import { listen, unable } from './mic.js';

const KEY = 'aetherrf.voice';
const usual = { key: 'F8', aloud: true, check: false, microphone: '', speaker: '', voice: '', speed: 0, pitch: 0, wake: '', ways: {}, notices: true };
let mine;
try { mine = { ...usual, ...JSON.parse(localStorage.getItem(KEY)) }; } catch { mine = { ...usual }; }
// prefers is what this browser remembers. It stays here, because each device has its own microphone.
export const prefers = () => mine;
export function prefer(change) { mine = { ...mine, ...change }; localStorage.setItem(KEY, JSON.stringify(mine)); tell(); }

// voices is how many things were heard since the microphone opened, and calls how many began with the wake word.
// phase: idle, opening, listening, writing or speaking. waiting: empty, or how handsfree.js listens beside it.
export const voice = { phase: 'idle', waiting: '', level: 0, voices: 0, calls: 0, said: '', problem: '', about: null };
const listeners = new Set();
export function onVoice(f) { listeners.add(f); return () => listeners.delete(f); }
const tell = () => { for (const f of listeners) f(); };
export const set = (change) => { Object.assign(voice, change); tell(); };

let soon;
// took keeps how the station says it is. Off is normal.
export function took(about) {
  clearTimeout(soon);
  // While it is being turned on, someone waits for it.
  if (['downloading', 'starting'].includes(about?.state)) soon = setTimeout(() => (listeners.size ? learn() : null), 1500);
  set({ about });
}
// learn asks for it.
export async function learn() {
  let about = null;
  try { about = await get('/v1/voice'); } catch { /* It is as if there were none. */ }
  took(about);
  return about;
}

let out = null; // Its own, so that a voice can come from another speaker than a broadcast.
export function unlock() {
  out ||= new AudioContext();
  out.resume().catch(() => {});
}
async function toSpeaker() {
  if (!out.setSinkId || out.sinkId === mine.speaker) return;
  await out.setSinkId(mine.speaker).catch(() => out.setSinkId('').catch(() => {})); // It was unplugged.
}
export const route = (type) => { if (navigator.audioSession) navigator.audioSession.type = type; };

// sounds is how the station sounds here: as chosen for this device, and otherwise as for everyone.
export function sounds() {
  const all = voice.about?.usual;
  if (!all) return {};
  const known = voice.about.voices.some((v) => v.id === mine.voice);
  return { voice: known ? mine.voice : all.voice, speed: mine.speed || all.speed, pitch: mine.pitch || all.pitch };
}

let turn = 0; // Each press and each answer is a new one, and what belongs to an older one is dropped.
let mic = null;
let node = null;

// quiet ends whatever goes on, at once, and throws away what was not understood yet.
export function quiet() {
  turn += 1;
  mic?.close();
  mic = null;
  node?.stop();
  node = null;
  hush('');
  route(voice.waiting ? 'play-and-record' : 'auto');
  set({ phase: 'idle', level: 0, said: '' });
}

// begin opens the microphone. It must be called from a press. full() is called if someone talks for
// as long as the station takes.
export async function begin(full) {
  quiet();
  const me = turn;
  const why = unable();
  if (why) { set({ problem: why }); return; }
  unlock();
  hush('mic');
  route('play-and-record');
  set({ phase: 'opening', problem: '' });
  try {
    const got = await listen({
      id: mine.microphone, most: voice.about?.longest_seconds || 30, full,
      level: (level) => { if (me === turn) set({ level }); },
      lost: () => { if (me === turn) { quiet(); set({ problem: 'The microphone was disconnected. Press again to use another one.' }); } },
    });
    if (me !== turn) { got.close(); return; }
    mic = got;
    set({ phase: 'listening', problem: got.other ? `The microphone that you chose is not connected. This is ${got.name || 'the usual one'}.` : '' });
  } catch (err) {
    if (me !== turn) return;
    quiet();
    set({ problem: err.message });
  }
}

// end closes the microphone and returns the words, or nothing.
export async function end() {
  if (!mic) { quiet(); return ''; }
  const me = turn;
  const got = mic;
  mic = null;
  set({ phase: 'writing', level: 0 });
  hush('');
  route(voice.waiting ? 'play-and-record' : 'auto');
  try {
    const { wav, seconds, loudest } = await got.end();
    if (me !== turn) return '';
    let problem = '';
    let text = '';
    if (seconds < 0.4) problem = 'That was too short. Hold the button while you speak, or tap it and speak.';
    else if (loudest < 0.003) problem = 'The microphone gave only silence. Is it muted, or is another one chosen under Settings, Voice?';
    else ({ text } = await post('/v1/voice/transcriptions', wav));
    if (me !== turn) return '';
    if (!problem && !text) problem = 'No words were understood. Try again, closer to the microphone.';
    set({ phase: 'idle', problem });
    return text;
  } catch (err) {
    if (me === turn) set({ phase: 'idle', problem: err.message });
    return '';
  }
}

// say plays the sentences of an answer.
export const say = (discussion, number, sentences) => speak(`/v1/discussions/${discussion}/questions/${number}/speech`, (i) => ({ sentence: i + 1 }), sentences);

// sample plays a sentence of the station, to hear how it sounds.
export const sample = () => speak('/v1/voice/sample', () => ({}), ['This is how I sound.']);

// announce plays the summary of a view, unless something else is going on or nobody has used the page.
export function announce(view) {
  if (!view.say || !mine.notices || voice.about?.state !== 'ready' || voice.phase !== 'idle' || voice.waiting === 'now') return;
  if (document.hidden || navigator.userActivation?.hasBeenActive === false) return;
  speak('/v1/dashboard/speech', (i) => ({ view: view.id, sentence: i + 1 }), view.say);
}

// speak plays sentences, one after the other. The next one is fetched while one plays.
async function speak(path, query, sentences) {
  quiet();
  const me = turn;
  unlock();
  hush('voice');
  route(voice.waiting ? 'play-and-record' : 'playback');
  set({ phase: 'speaking', problem: '' });
  const fetched = async (i) => {
    const q = new URLSearchParams({ ...query(i), ...sounds() });
    return out.decodeAudioData(await (await blob(`${path}?${q}`)).arrayBuffer());
  };
  try {
    await toSpeaker();
    let next = fetched(0);
    for (let i = 0; i < sentences.length; i += 1) {
      const buffer = await next;
      if (me !== turn) return;
      if (i + 1 < sentences.length) { next = fetched(i + 1); next.catch(() => {}); }
      if (out.state !== 'running') throw new Error('The browser lets the page speak only after a click. Press “Hear it”.');
      set({ said: sentences[i] });
      await new Promise((resolve) => {
        node = new AudioBufferSourceNode(out, { buffer });
        node.connect(out.destination);
        node.onended = resolve;
        node.start();
      });
      if (me !== turn) return;
    }
    quiet();
  } catch (err) {
    if (me !== turn) return;
    quiet();
    set({ problem: err instanceof Refused || err.message ? err.message : 'The answer could not be spoken.' });
  }
}

// chime plays a short tone, to find out which speaker is the chosen one.
export async function chime() {
  unlock();
  await toSpeaker();
  const tone = new OscillatorNode(out, { frequency: 660 });
  const soft = new GainNode(out, { gain: 0.2 });
  tone.connect(soft).connect(out.destination);
  tone.start();
  soft.gain.setTargetAtTime(0, out.currentTime + 0.4, 0.05);
  tone.stop(out.currentTime + 0.8);
}
