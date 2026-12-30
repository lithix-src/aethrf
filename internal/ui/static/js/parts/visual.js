// One visual with its frame: what it shows, how to read it, how old it is, and the others
// that fit the same signal. The station's own model puts one above the chat, and an agent
// elsewhere gives a link to one. The station says what fits (GET /v1/visuals), and nothing
// here uses the receiver.
import { h, swap } from '../lib/dom.js';
import { get } from '../lib/api.js';
import { hertz, when } from '../lib/format.js';
import { going, live, watch } from '../lib/live.js';
import { reads } from '../lib/bands.js';
import { profile, simulated, state } from '../lib/store.js';
import { blockedLive, goLive, listenButton, listenNote } from './golive.js';
import { watchButton, watchNote } from './screen.js';
import { alarm, badge, card, choice, note, select } from './fields.js';
import { drawers, onPictures, onScreen, onTheAir } from './drawers.js';
import { kinds } from './messages.js';
import { lookButton } from './pictures.js';

const natures = { analog: 'Analog', digital: 'Digital', mixed: 'Analog or digital' };
const periods = [['1', 'Last hour'], ['6', 'Last 6 hours'], ['24', 'Last 24 hours'], ['168', 'Last 7 days']];
const PARAMETERS = ['visual', 'observation_id', 'frequency_hz', 'kind', 'hours'];

// about returns the parameters for the station that lead to the same.
const about = (look) => Object.fromEntries((look.page ? [...new URLSearchParams(look.page.split('?')[1])] : Object.entries(look)).filter(([k, v]) => PARAMETERS.includes(k) && v));

// visualsFor asks what fits. Without a visual it is all of them, best first.
export const visualsFor = async (look) => (await get('/v1/visuals', about(look))).visuals;

// best is the first one with something to see, or the first one.
export const best = (all) => all.find((v) => v.ready) || all[0];

export const named = (look) => {
  const who = look.kind && look.visual !== 'sound' && kinds[look.kind].title.toLowerCase();
  return [look.title, look.frequency_hz && !who ? hertz(look.frequency_hz) : '', who].filter(Boolean).join(', ');
};

// visual shows `look`, one answer of the station. moved(look) is called when someone chooses
// another one in it. The result has { el, update(), close() }.
export async function visual(look, moved = () => {}) {
  const kept = {}; // What someone picked. It stays when new data comes in, or another visual is chosen.
  const el = h('div', { class: 'stack visual', 'data-testid': 'visual' });
  const problem = h('div', {});
  const { visual: first, hours: _, ...anchor } = about(look);
  // A map of everyone is about no single signal, so only the messages belong to it.
  const everyone = !Object.keys(anchor).length && ['map', 'messages'].includes(first);
  let fits = everyone ? [{ visual: 'map', title: 'Map' }, { visual: 'messages', title: 'Messages' }] : await visualsFor(anchor).catch(() => []);
  if (!fits.some((v) => v.visual === look.visual)) fits = [look, ...fits];
  let drawn = null;
  let wasLive = false;
  let closed = false;
  let turn = 0;
  let seen = state.latest?.id;

  const reading = () => (going() ? reads(profile(live.job?.profile_id)) : '');
  const fromLive = () => !fixed() && ((look.visual === 'sound' && onTheAir(look)) || (look.visual === 'video' && onScreen(look)) || (look.visual === 'pictures' && onPictures(look)) || (look.visual === 'map' && ['aircraft', 'ships'].includes(reading()) && (!look.kind || look.kind === reading())) || (look.visual === 'spectrum' && going() && live.frame && look.frequency_hz && look.frequency_hz >= live.frame.startHz && look.frequency_hz <= live.frame.startHz + live.frame.levels.length * live.frame.binHz));
  const fixed = () => Boolean(about(look).observation_id);
  const age = h('span', { class: 'tags actions' });
  const drawAge = () => swap(age, simulated() ? badge('simulated', 'Simulated') : null, fromLive() ? badge('data', 'Live') : look.newest_at && badge('', `Recorded, ${when(look.newest_at, true)}`));

  // A map can also be filled from a live session, which a person starts with the button.
  function nothing() {
    const kind = look.kind || (look.visual === 'map' ? 'aircraft' : '');
    const recipe = kind && !going() && !fixed() && state.finds.map((e) => e.decoder).find((d) => d && reads(d) === kind && (kind !== 'devices' || d.ism_sensors.frequency_hz === look.frequency_hz));
    return h('div', { class: 'stack', 'data-testid': 'missing' }, note(['sound', 'video'].includes(look.visual) ? 'No recording yet' : 'Nothing to see yet', look.missing),
      look.visual === 'sound' && look.frequency_hz && [h('div', { class: 'actions' }, listenButton(look.frequency_hz, 'Listen live')), listenNote()], look.visual === 'video' && look.frequency_hz && [h('div', { class: 'actions' }, watchButton(look.frequency_hz, 'Watch live')), watchNote()], look.visual === 'pictures' && !fixed() && h('div', { class: 'actions' }, lookButton(look.frequency_hz || 0)), recipe && !blockedLive(recipe) && h('div', { class: 'actions' }, goLive(recipe, `Read ${kinds[kind].many} live`, ''), h('span', { class: 'dim small' }, 'Uses the receiver until you stop.')));
  }

  async function draw() {
    const mine = ++turn;
    wasLive = Boolean(fromLive());
    const next = look.ready || wasLive ? await drawers[look.visual]({ ...look, fixed: fixed() }, kept) : { parts: [nothing()] };
    if (mine !== turn || closed) { next.close?.(); return; }
    drawn?.close?.();
    drawn = next;
    swap(problem);
    drawAge();
    const timed = look.hours && (periods.some(([v]) => v === String(look.hours)) ? periods : [[String(look.hours), `Last ${look.hours} hours`], ...periods]);
    swap(el, card({ is: ['measured', 'Shown for you'] }, h('header', {}, h('div', { class: 'actions' }, h('h2', {}, look.title), look.frequency_hz ? badge('', hertz(look.frequency_hz)) : null, look.kind && look.visual !== 'sound' ? badge('good', kinds[look.kind].title) : null), age),
      h('p', { class: 'soft small' }, natures[look.nature] && badge('', natures[look.nature]), ['map', 'messages'].includes(look.visual) ? ` ${look.shows}` : ` ${look.signal}, likely from the frequency alone. ${look.shows}`),
      h('div', { class: 'actions looks' }, fits.length > 1 && choice('Shown as', fits.map((v) => ({ value: v.visual, label: v.title })), look.visual, (name) => change({ visual: name })),
        timed && select('Period', timed, String(look.hours), (n) => change({ hours: n }))),
      problem, next.parts,
      h('details', {}, h('summary', {}, 'How to read it, and what you can do'), h('p', { class: 'small' }, look.read), h('p', { class: 'small soft' }, look.use))));
  }

  async function change(step) {
    const mine = ++turn;
    try {
      const found = await visualsFor({ ...about(look), ...step });
      if (mine !== turn || closed || !found.length) return;
      [look] = found;
      moved(look);
      await draw();
    } catch (err) { if (!closed) swap(problem, alarm(err.message)); }
  }

  await draw();
  const off = watch((what) => { if (what === 'state') { if (!look.ready && Boolean(fromLive()) !== wasLive) draw().catch(() => {}); else drawAge(); } });
  return {
    el,
    // New records are followed, unless one record is shown.
    update() {
      if (fixed() || state.silentSince || seen === state.latest?.id) return;
      seen = state.latest?.id;
      change({}).catch(() => {});
    },
    close() { closed = true; off(); drawn?.close?.(); },
  };
}
