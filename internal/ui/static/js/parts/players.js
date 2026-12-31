// What the page does when the local agent answers with an action: it opens the player or the view
// that fits on the page, with the login of the person. The station decides what fits
// (see internal/discuss/do.go), and this file has one entry for each name that it uses.
import { h, region } from '../lib/dom.js';
import { get } from '../lib/api.js';
import { when } from '../lib/format.js';
import { begin, end, mine } from '../lib/fresh.js';
import { finish, forget, going, hearing, live, picturing, start, watch, watching } from '../lib/live.js';
import { onRadio } from '../lib/radios.js';
import { speaker } from '../lib/sound.js';
import { tube } from '../lib/tube.js';
import { block, link } from './fields.js';
import { blockedListening, blockedLive, listenTo } from './golive.js';
import { onAir, over, reading } from './onair.js';
import { player } from './player.js';
import { steer } from './steer.js';
import { blockedWatching, videoPlayer, watchTelevision } from './screen.js';
import { visual, visualsFor } from './visual.js';

// session shows the live session of this page: the sound, the television, the pictures, the
// levels, or who is heard.
// With a map, that is on top.
async function session(map) {
  const air = onAir({ changed: () => { body.update(); } });
  const ended = region({}, () => [live.phase === 'over' && live.end], () => live.phase === 'over' && over());
  const body = region({ class: 'stack' }, () => [going(), hearing(), watching(), picturing(), reading()], () => going() && [map?.el, air.screen, air.shots, air.sound, air.said, !reading() && !watching() && !picturing() && (hearing()
    ? h('details', { 'data-testid': 'its-spectrum' }, h('summary', {}, 'Its spectrum'), air.picture) : air.picture)]);
  const off = watch((what) => what === 'state' && ended.update());
  return {
    el: h('div', { class: 'stack', 'data-testid': 'on-air' }, air.bar, air.problem, air.held, ended, body),
    update() { air.update(); map?.update(); },
    close() { off(); air.close(); map?.close(); if (live.phase === 'over') forget(); },
  };
}

// recorded shows what a record kept, in the player that `show` makes for each.
async function recorded(id, kept, what, show) {
  const o = await get(`/v1/observations/${id}`);
  const all = (o[kept] || []).filter((r) => r.state === 'available');
  if (!all.length) throw new Error(`The station no longer keeps the ${what} of that record.`);
  return {
    el: h('div', { ...block('heard', 'Kept'), class: 'stack card', 'data-testid': `recorded-${what}` }, h('h2', {}, `Recorded ${when(o.started_at, true)}`), all.map((r, i) => show(r, o, { now: i === 0 })), h('div', { class: 'actions' }, link(`#/record/${id}`, 'Open the record', 'small', 'records'))),
    update() {}, close: () => player.release(),
  };
}

// players has what plays each kind of content. Each gets the action and whether it is live.
const players = {
  async audio(action) {
    if (action.observation_id) return recorded(action.observation_id, 'recordings', 'sound', player);
    if (blockedListening()) throw new Error(blockedListening());
    await listenTo(action.frequency_hz, { stay: true });
    return session();
  },
  async video(action) {
    if (action.observation_id) return recorded(action.observation_id, 'videos', 'video', videoPlayer);
    if (blockedWatching()) throw new Error(blockedWatching());
    await watchTelevision(action.frequency_hz, action.program || 0, { stay: true });
    return session();
  },
};

const does = {
  control: (action) => steer(action), // About what plays already, so nothing is placed.
  listen: (action) => players[action.player](action),
  play_recording: (action) => players[action.player](action),
  async go_live(action) {
    const why = blockedLive({ id: action.profile_id });
    if (why) throw new Error(why);
    start({ profile_id: action.profile_id, ...onRadio() });
    if (!['aircraft', 'ships'].includes(action.kind)) return session();
    const [found] = await visualsFor({ visual: 'map', kind: action.kind });
    return session(await visual(found));
  },
  async refresh() {
    await begin(); // “Here now” shows how far it is, so nothing is placed.
    return null;
  },
  async stop() {
    document.querySelectorAll('audio, video').forEach((one) => one.pause());
    if (going() && live.job) await finish();
    else if (await mine()) await end();
    return null;
  },
};

// carryOut does one action. It returns what to place on the page, or null for nothing.
export async function carryOut(action) {
  if (!does[action.action] || (action.player && !players[action.player])) throw new Error('This page cannot do that yet. Reload it to get the version of the station.');
  return does[action.action](action);
}

// ready is called from a click on Ask. A browser allows sound only after one, and the answer
// comes later.
export function ready(question) {
  if (/\b(play|listen|hear|tune|put on|connect|hook|patch|next|previous|unmute|louder|volume|sound|record)\b/i.test(question)) speaker.unlock();
  if (/\b(watch|channel|tv|television|connect|play|next|previous)\b/i.test(question)) tube.unlock();
}
