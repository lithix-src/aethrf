// The button to talk with the station, and what it is doing now.
import { h, icon, region, swap } from '../lib/dom.js';
import { begin, end, learn, onVoice, prefers, quiet, voice } from '../lib/voice.js';
import { deaf, start, stop as rest, wakeWord, way } from '../lib/handsfree.js';
import { isOwner } from '../lib/store.js';
import { button } from './fields.js';

const HELD = 400; // Milliseconds. A shorter press starts, and the next one ends.
const phones = '#/settings/phone';
const words = {
  insecure: ['A browser gives a page the microphone only over an encrypted connection, or on the station’s own computer. ', h('a', { href: phones }, 'Open the encrypted way in')],
  old: ['This browser cannot record sound for a page. A recent Chrome, Edge, Firefox or Safari can.'],
};
export const problemOf = () => words[voice.problem]?.map((x) => (x.cloneNode ? x.cloneNode(true) : x)) || voice.problem;

const doing = () => ({
  opening: 'Opening the microphone…', listening: 'Listening. Speak now.', writing: 'Writing down what you said…', speaking: 'Speaking',
}[voice.phase]);

// talker listens to a press, on a button or on the key. heard(text) gets the words, and starts() is called first.
export function talker({ starts, heard }) {
  let since = 0;
  let pressed = false;
  const talking = () => ['opening', 'listening'].includes(voice.phase);
  const finish = async () => { const text = await end(); if (text) heard(text); };
  const down = () => {
    if (pressed) return;
    pressed = true;
    if (voice.waiting) { since = 0; quiet(); rest(); return; }
    if (way().way !== 'press') { since = 0; start({ starts, heard }); return; }
    if (talking()) { since = 0; finish(); return; }
    if (voice.phase === 'writing') return;
    since = performance.now();
    starts();
    begin(finish);
  };
  const up = () => {
    pressed = false;
    if (!since || voice.phase !== 'listening') return;
    if (performance.now() - since > HELD) finish();
    since = 0;
  };
  const key = (e, does) => {
    if (e.key !== prefers().key || e.ctrlKey || e.altKey || e.metaKey || document.querySelector('dialog[open]')) return;
    e.preventDefault();
    if (!e.repeat) does();
  };
  const onDown = (e) => key(e, down);
  const onUp = (e) => key(e, up);
  document.addEventListener('keydown', onDown);
  document.addEventListener('keyup', onUp);

  const level = h('i', { class: 'level' });
  const label = h('span', {});
  const el = h('button', {
    type: 'button', class: 'button mic', 'data-testid': 'mic',
    onpointerdown: (e) => { if (e.button) return; el.setPointerCapture(e.pointerId); down(); },
    onpointerup: up, onpointercancel: up,
    onclick: (e) => { if (e.detail === 0) { down(); up(); } }, // Enter, or a program that reads the screen aloud.
    oncontextmenu: (e) => e.preventDefault(), // A long press on a phone.
  }, icon('mic'), label, level);
  const update = () => {
    const on = talking();
    el.hidden = !voice.about || ['off', 'downloading'].includes(voice.about.state) || Boolean(voice.about.download?.failed);
    el.disabled = voice.phase === 'writing';
    const free = way().way !== 'press';
    el.setAttribute('aria-pressed', String(on || Boolean(voice.waiting)));
    el.setAttribute('aria-label', voice.waiting ? 'Stop listening' : free ? 'Listen all the time' : on ? 'Stop talking and ask' : 'Talk to the station');
    el.title = `${free ? 'The microphone stays open until you press again' : 'Hold it and speak, or tap it, speak and tap again'}${prefers().key ? `. Key: ${prefers().key}` : ''}`;
    label.textContent = voice.waiting ? 'Stop' : free ? 'Listen' : on ? 'Done' : 'Talk';
    el.dataset.phase = voice.phase;
    level.style.width = `${Math.round(voice.level * 100)}%`;
  };
  const stop = onVoice(update);
  update();
  learn();
  return {
    el,
    close() {
      stop();
      document.removeEventListener('keydown', onDown);
      document.removeEventListener('keyup', onUp);
      rest();
      if (voice.phase !== 'idle') quiet();
    },
  };
}

const waits = () => (voice.waiting === 'opening' ? 'Opening the microphone…' : voice.waiting === 'now' ? 'Yes? Say what you want.' : deaf() ? 'Not listening while something plays here. With a wake word it would.'
  : voice.waiting === 'word' ? `Say “${wakeWord().title}” and what you want.` : 'Listening. Just speak.');

// voiceLine says what the voice is doing, or what is wrong with it, in one place of one size.
export function voiceLine() {
  const el = region({ class: 'small voice-line', role: 'status', 'data-testid': 'voice-line' }, () => [voice.phase, voice.said, voice.problem, voice.about?.state, voice.waiting, deaf()], () => {
    if (voice.phase === 'speaking') return h('span', {}, icon('sound'), voice.said || 'Speaking…');
    if (voice.phase !== 'idle') return h('span', { class: 'soft' }, doing(), voice.phase === 'listening' && voice.problem && ` ${voice.problem}`);
    if (voice.problem) return h('span', { class: 'warn' }, problemOf());
    if (voice.waiting) return h('span', { class: 'soft' }, waits());
    if (voice.about?.state === 'starting') return h('span', { class: 'soft' }, 'The voices are being loaded. This takes up to a minute.');
    if (voice.about?.state === 'unavailable') return h('span', { class: 'soft' }, voice.about.detail);
    return null;
  });
  return el;
}

// voiceState is a row of the Receiver card. It has its place there always, once speech is on, so that nothing moves.
export function voiceState() {
  const el = h('div', { 'data-testid': 'voice-state', class: 'voice-state' });
  const draw = region({}, () => [voice.phase, voice.about?.state, voice.waiting, deaf()], () => {
    if (!voice.about || voice.about.state === 'off') return null;
    const not = voice.phase === 'idle' && { unavailable: 'Not ready', downloading: 'Downloading its voices', starting: 'Loading its voices' }[voice.about.state];
    const now = not || { idle: !voice.waiting ? 'Microphone closed' : deaf() ? 'Microphone open, paused' : voice.waiting === 'word' ? `Waiting for “${wakeWord().title}”` : 'Microphone open', opening: 'Opening the microphone', listening: 'Listening to you', writing: 'Writing it down', speaking: 'Speaking' }[voice.phase];
    return [h('div', { class: 'setting' }, h('span', {}, 'Voice'), h('span', { class: 'actions' }, h('span', { class: voice.phase === 'idle' && !voice.waiting ? 'soft' : 'data' }, now), voice.phase === 'speaking' && button('Stop', quiet, { tone: 'small', mark: 'stop' })))];
  });
  const stop = onVoice(() => draw.update());
  swap(el, draw);
  return { el, close: stop };
}

// how tells an owner where talking is turned on, and nobody else.
export const how = () => voice.about?.state === 'off' && isOwner() && h('a', { href: '#/settings/voice' }, 'Talk instead of typing');
