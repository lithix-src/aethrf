// Settings, Voice: which microphone, speaker and voice this device uses, and whether they work.
import { h, region, swap } from '../lib/dom.js';
import { devices } from '../lib/mic.js';
import { chime, learn, onVoice, prefer, prefers, voice } from '../lib/voice.js';
import { setWay, wakeWord, way } from '../lib/handsfree.js';
import { can, isOwner } from '../lib/store.js';
import { badge, button, card, note, select, toggle } from './fields.js';
import { agentName } from './agentname.js';
import { talker, voiceLine } from './voice.js';
import { voiceSwitch } from './voiceswitch.js';

const ways = [['press', 'When I press the button or the key'], ['word', 'When I say a wake word'], ['sound', 'As soon as I speak']];
const about = {
  word: 'Press Listen once. The microphone then stays open, and the station acts only on what follows the wake word. Everything else is forgotten at once.',
  sound: 'Press Listen once. The microphone then stays open, and every voice near it counts as a question. For a quiet room, a headset or a radio.',
};
const senses = [['low', 'Only loud'], ['normal', 'Normal'], ['high', 'Also quiet']];
const keys = [['F8', 'F8'], ['F9', 'F9'], ['Pause', 'Pause'], ['', 'None']];

export function voicePage() {
  let list = { microphones: [], speakers: [] };
  let here = true;
  const understood = h('p', { 'data-testid': 'understood' });
  const refreshed = async () => { list = await devices(); if (here) fields.update(); };
  const pick = (label, kind, chosen, usual) => {
    const known = list[kind].map((d, i) => [d.deviceId, d.label || `Number ${i + 1}`]);
    const gone = chosen && !known.some(([id]) => id === chosen) ? [[chosen, 'Chosen before, not connected now']] : [];
    return select(label, [['', usual], ...known, ...gone], chosen, (id) => prefer({ [kind.slice(0, -1)]: id }));
  };
  const named = () => list.microphones.some((d) => d.label);
  const fields = region({ class: 'stack' }, () => [list, voice.about, prefers()], () => voice.about && [
    pick('Microphone', 'microphones', prefers().microphone, 'The usual one of this device'),
    !named() && h('p', { class: 'dim small' }, 'The browser names the microphones after you used one here once.'),
    select('It starts', ways, way().way, (one) => setWay({ way: one })),
    about[way().way] && h('p', { class: 'dim small', 'data-testid': 'its-way' }, about[way().way]),
    way().way === 'word' && select('Wake word', voice.about.wake_words.map((w) => [w.id, w.title]), wakeWord().id, (wake) => prefer({ wake })),
    way().way !== 'press' && select('Voices that count', senses, way().sense, (sense) => setWay({ sense })),
    'setSinkId' in AudioContext.prototype ? pick('Speaker for the voice', 'speakers', prefers().speaker, 'The usual one of this device')
      : h('p', { class: 'dim small' }, 'In this browser, the voice comes from the speaker that the device uses for everything.'),
    select('Voice', voice.about.voices.map((v) => [v.id, v.title]), prefers().voice || voice.about.voices[0]?.id, (id) => prefer({ voice: id })),
    select('Key to talk', keys, prefers().key, (key) => prefer({ key })),
    toggle('Speak the answers', prefers().aloud, (aloud) => prefer({ aloud })),
    toggle('Read aloud what a view shows, if an agent asks for it', prefers().notices, (notices) => prefer({ notices })),
    toggle('Let me check the words before they are asked', prefers().check, (check) => prefer({ check })),
    h('p', { class: 'dim small' }, 'This browser remembers these, so that each device has its own.')]);

  const talk = talker({ starts() { swap(understood); }, heard(text) { swap(understood, 'Understood: ', h('strong', {}, text)); refreshed(); } });
  const line = voiceLine();
  const calls = region({ class: 'small', role: 'status', 'data-testid': 'calls' }, () => [voice.waiting, voice.voices, wakeWord()], () => {
    if (!voice.waiting || way().way !== 'word') return null;
    const seldom = voice.voices > 2 && voice.calls < 0.7 * voice.voices;
    return h('p', { class: seldom ? 'warn' : 'soft' }, voice.voices ? `Begun with “${wakeWord().title}”: ${voice.calls} of ${voice.voices}.` : `Say “${wakeWord().title}, can you hear me?” a few times. This counts how often it was understood.`,
      seldom && ' If you said it each time, speak closer to the microphone, or choose another word.');
  });
  const name = agentName(learn);
  const turn = voiceSwitch();
  const states = { ready: ['good', 'Ready'], unavailable: ['warn', 'Not ready'], off: ['', 'Off'], downloading: ['', 'Downloading'], starting: ['', 'Starting'] };
  const box = region({ class: 'split' }, () => [voice.about?.state, voice.about?.download?.failed, voice.about?.can_switch], () => {
    const { about } = voice;
    if (!about) return h('p', { class: 'soft' }, 'Asking the station…');
    const head = h('header', {}, h('h2', {}, 'Talk with the station'), badge(...states[about.state]));
    if (about.state === 'off' || about.state === 'downloading' || about.download?.failed) {
      return [card({ is: 'set', 'data-testid': 'voice-off' }, head, h('p', {}, 'You can ask the local agent with your voice, and hear short answers. The computer of the station does all of it, and once the voices are there it works without the internet.'),
        about.can_switch ? turn.el : isOwner() ? [h('p', {}, 'This station was started without its speech program. In its folder, on its computer, this adds it and turns it on:'), h('pre', { class: 'given' }, 'task up\ntask voice:on')] : h('p', { class: 'soft' }, 'The owner of the station can turn it on.')), name];
    }
    return [card({ is: 'set' }, head, about.state === 'unavailable' && note('Not ready', about.detail, 'warn', 'warn'), about.state === 'starting' && !about.can_switch && h('p', { class: 'soft' }, 'The voices are being loaded. This takes up to a minute.'), about.state !== 'starting' && fields, about.can_switch && turn.el),
      h('div', { class: 'stack' }, isOwner() || can('discuss') ? card({ is: 'act', 'data-testid': 'voice-test' }, h('h2', {}, 'Try it'), h('p', { class: 'soft' }, 'Say something. The station writes down what it understood, and asks nobody.'), h('div', { class: 'actions' }, talk.el, button('Play a tone', chime, { mark: 'sound' })), line, calls, understood)
        : note('This login cannot talk', 'Ask the owner for a login with the scope “discuss”.', '', 'lock'),
      name,
      card({ is: 'know' }, h('h2', {}, 'What happens to your voice'), h('p', { class: 'soft' }, 'The microphone opens only when you press. It closes when you are done, or when you press again or leave the page if it listens all the time. The sound goes to the station, becomes words there, and is forgotten. The words are a question like one that you type: the station keeps it, and asks the model that its owner chose.'),
        h('p', { class: 'soft' }, 'The radio never sends. Your voice goes to the station only.')))];
  });
  const stop = onVoice(() => { box.update(); turn.update(); if (voice.about) fields.update(); line.update(); calls.update(); });
  const plugged = () => refreshed();
  navigator.mediaDevices?.addEventListener?.('devicechange', plugged);
  learn();
  refreshed().catch(() => {});
  return { el: box, close() { here = false; stop(); talk.close(); navigator.mediaDevices?.removeEventListener?.('devicechange', plugged); } };
}
