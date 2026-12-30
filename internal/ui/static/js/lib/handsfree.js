// Talking without a hand: the microphone stays open, from a press until another one or until the page
// is left, and what someone says becomes a question. With a wake word only what follows it does.
import { post } from './api.js';
import { makeEar } from './ear.js';
import { overhear, unable } from './mic.js';
import { speaker } from './sound.js';
import { tube } from './tube.js';
import { chime, prefer, prefers, quiet, route, set, unlock, voice } from './voice.js';

const PATIENCE = 8000; // Milliseconds for the question, after the wake word alone.
const ECHO = 500; // The room still sounds of what this page played.

// The way of the microphone that is chosen: press, word or sound, and how loud a voice has to be.
export const way = () => ({ way: 'press', sense: 'normal', ...prefers().ways?.[prefers().microphone] });
export const setWay = (change) => { stop(); prefer({ ways: { ...prefers().ways, [prefers().microphone]: { ...way(), ...change } } }); };
export const wakeWord = () => { const all = voice.about?.wake_words || []; return all.find((w) => w.id === prefers().wake) || all[0]; };

let open = null; // { close() }
let turn = 0;

export function stop() {
  if (!voice.waiting) return;
  turn += 1;
  open?.close();
  open = null;
  set({ waiting: '', level: 0 });
  if (voice.phase === 'idle') route('auto');
}

const loud = (el) => !el.paused && !el.muted && el.volume > 0;
const audible = () => voice.phase === 'speaking' || speaker.playing() || loud(tube.el) || [...document.querySelectorAll('audio, video')].some(loud);

// start has to be called from a press. starts() is called when something was meant for the station,
// and heard(words) follows.
export async function start({ starts, heard }) {
  stop();
  quiet();
  const why = unable();
  if (why) { set({ problem: why }); return; }
  turn += 1;
  const me = turn;
  const { way: how, sense } = way();
  const word = how === 'word';
  const ear = makeEar({ sense, most: voice.about?.longest_seconds || 30 });
  let deafUntil = 0;
  let busy = false;
  let until = 0; // The wake word was said alone, and the question may follow.
  unlock();
  route('play-and-record');
  set({ waiting: 'opening', problem: '', voices: 0, calls: 0 });

  // Without a wake word, the page would take the radio or itself for a person.
  const listening = {
    most: ear.most,
    take(...sound) {
      if (!word && audible()) deafUntil = Date.now() + ECHO;
      if (Date.now() < deafUntil) { ear.deaf(); return null; }
      return ear.take(...sound);
    },
  };

  async function take(make) {
    if (busy) return; // Someone else in the room. The one before comes first.
    busy = true;
    const ended = Date.now();
    try {
      const { wav, seconds } = await make();
      const goesOn = ended - 1000 * seconds < until; // Begun in time. It may end later.
      if (me !== turn) return;
      const { text, woken } = await post(`/v1/voice/transcriptions${word && !goesOn ? `?wake=${wakeWord().id}` : ''}`, wav);
      if (me !== turn) return;
      if (word && !goesOn) set({ voices: voice.voices + 1, calls: voice.calls + woken });
      if (word && !goesOn && !woken) return;
      if (woken && !text) { quiet(); until = Date.now() + PATIENCE; set({ waiting: 'now', problem: '' }); setTimeout(() => { if (me === turn && voice.waiting === 'now' && !busy) set({ waiting: how }); }, PATIENCE); chime(); return; }
      if (!text) return; // A noise.
      until = 0;
      set({ waiting: how, problem: '' });
      quiet();
      starts();
      heard(text);
    } catch (err) {
      if (me !== turn || err.reason === 'voice_busy') return;
      if (err.reason) stop();
      set({ problem: err.message });
    } finally { busy = false; }
  }

  try {
    const got = await overhear({
      id: prefers().microphone, ear: listening, heard: take,
      level: (level) => { if (me === turn && Math.abs(level - voice.level) > 0.02) set({ level }); },
      lost: () => { if (me === turn) { stop(); set({ problem: 'The microphone was disconnected. Press again to use another one.' }); } },
    });
    if (me !== turn) { got.close(); return; }
    open = got;
    set({ waiting: how, problem: got.other ? `The microphone that you chose is not connected. This is ${got.name || 'the usual one'}.` : '' });
  } catch (err) {
    if (me !== turn) return;
    stop();
    set({ problem: err.message });
  }
}

// deaf says why nothing is taken at the moment, although the microphone is open.
export const deaf = () => voice.waiting === 'sound' && audible();
let was = false;
setInterval(() => { if (deaf() !== was) { was = deaf(); set({}); } }, 500);
