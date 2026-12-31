// Starts the page: sign-in, the frame around every screen, and which screen to show.
import { asset, h, icon, region, swap, ticking } from './lib/dom.js';
import { forget } from './lib/live.js';
import { NoAnswer, ownSecret, Refused, signedIn, signIn, signOut, whenLoginEnds } from './lib/api.js';
import { signedOut as forgetPeople } from './lib/others.js';
import { forgetRoot, takeRootCode, useRootCode, whenRootChanges } from './lib/root.js';
import { signedOut } from './lib/us.js';
import { signedOut as leaveMesh } from './lib/mesh.js';
import { fault } from './lib/faults.js';
import { span, zone } from './lib/format.js';
import { broken, several } from './lib/radios.js';
import { license } from './lib/source.js';
import { isOwner, now, simulated, start, state, stop, subscribe } from './lib/store.js';
import { alarm, button } from './parts/fields.js';
import { rootLine } from './parts/root.js';
import { strip } from './parts/strip.js';
import { signInPage } from './views/signin.js';

// The menu, in three groups: what is there now, what was kept, and how the station is set up.
const menu = [['station', 'Station', 'pulse'], ['find', 'Find', 'search'], ['live', 'Live', 'live'], ['map', 'Map', 'map'], ['history', 'History', 'history'], ['queue', 'Queue', 'queue'], ['records', 'Records', 'records'], ['recipes', 'Recipes', 'recipes'], ['agents', 'Agents', 'agent'], ['settings', 'Settings', 'settings']];
const parts = [['Now', menu.slice(0, 4)], ['Kept', menu.slice(4, 7)], ['Set up', menu.slice(7)]];
const under = { plan: 'station', health: 'health', record: 'records', setup: 'settings', look: 'station', signals: 'station' };
const names = [...menu.map(([name]) => name), 'plan', 'health', 'record', 'setup', 'look', 'signals'];

let frame = null;
let view = null;
let turn = 0;
let unfold = () => {}; // Opens and closes the menu of a narrow screen.
let shown = ''; // The screen, without what follows its question mark.

function route() {
  const [path, query] = location.hash.replace(/^#\/?/, '').split('?');
  const [name, ...rest] = path.split('/').map(decodeURIComponent);
  return { name: names.includes(name) ? name : 'station', rest, query: new URLSearchParams(query) };
}

// A sign-in link has the login after the #, which browsers never send. Take it out of the
// address at once.
function takeLink() {
  const found = new URLSearchParams(location.hash.slice(1));
  if (found.has('device')) return 'This code is for a device or program that reports to the station, and not for a browser. Scan it there.';
  if (found.has('root')) takeRootCode(found.get('root'));
  if (found.has('sign-in')) signIn(found.get('sign-in'), true);
  else if (!found.has('root')) return undefined;
  history.replaceState(null, '', `/#/${found.get('to') || (found.has('sign-in') ? 'station' : 'settings/root')}`);
  return undefined;
}

function health() {
  if (simulated()) return ['simulated', 'Simulation'];
  if (state.station.hold) return ['fault', 'Held'];
  const [bad] = broken();
  return bad ? ['fault', several() ? `${bad.name}: ${fault(bad.reason).title}` : fault(bad.reason).title] : ['', 'Station online'];
}

function header() {
  const out = () => button('Sign out', () => { signOut(); leave(); }, { tone: 'quiet' });
  // On a narrow screen the list of screens is folded into a button.
  const list = h('div', { class: 'screens', id: 'screens' }, parts.map(([title, screens]) =>
    h('div', { class: 'screen-group', role: 'group', 'aria-label': title }, h('span', { class: 'says', 'aria-hidden': 'true' }, title), screens.map(([name, text, mark]) => h('a', { href: `#/${name}` }, icon(mark), text)),
      title === 'Set up' && isOwner() && h('button', { type: 'button', class: 'connect', onclick: () => { location.hash = '#/settings/devices'; } }, icon('link'), 'Connect a phone'))), out());
  const opener = button('Menu', () => unfold(!list.classList.contains('open')), { tone: 'menu-button', mark: 'queue', 'aria-expanded': 'false', 'aria-controls': 'screens' });
  unfold = (open) => { list.classList.toggle('open', open); opener.setAttribute('aria-expanded', String(open)); };
  list.addEventListener('click', () => unfold(false)); // Also for the screen that is shown already.
  const nav = h('nav', { 'aria-label': 'Screens' }, list,
    region({ class: 'state' }, health, () => { const [tone, text] = health(); return h('a', { href: '#/health', class: tone }, h('span', { class: `dot ${tone === 'fault' ? 'fault' : tone}` }), text); }));
  return h('header', { class: 'top' }, h('a', { class: 'brand', href: '#/station' }, h('img', { src: asset('icon.svg'), alt: '', width: 28, height: 28 }), 'AetherRF'), nav,
    h('span', { class: 'station-name' }, state.station.station_id), out(), opener);
}

function build() {
  const bar = strip();
  const main = h('main', { tabindex: '-1' });
  const stale = region({}, () => state.silentSince !== 0, () => state.silentSince !== 0 && h('div', { class: 'banner fault', 'data-testid': 'stale', role: 'alert' },
    'The station does not answer. This is what it said ', ticking(() => span(Date.now() - state.silentSince)), ' ago, not what is happening now. Trying again.'));
  const top = header();
  const root = rootLine();
  frame = { bar, main, stale, top, root };
  swap(document.body, top, bar, stale, root,
    simulated() && h('div', { class: 'banner simulated', 'data-testid': 'simulation' }, 'Simulation mode. Nothing here was measured by a radio. It is kept apart from real observations.'),
    main, h('footer', {}, h('span', {}, `${simulated() ? 'Simulated receiver' : state.radios[0].model} / Receive only / Stored on this station / ${state.station.version}`), license(), h('span', { class: 'mono' }, ticking(() => `${new Date(now()).toLocaleString('en-US', { dateStyle: 'medium', timeStyle: 'medium', hour12: false })} ${zone()}`))));
}

// part loads a screen. If the station was updated meanwhile, what this page would load is gone, so it starts anew.
const ANEW = 'aetherrf.anew';
async function part(name) {
  try {
    const found = await import(`./views/${name}.js`);
    sessionStorage.removeItem(ANEW);
    return found;
  } catch {
    if (sessionStorage.getItem(ANEW)) throw new Error('A part of this page did not arrive.');
    await fetch('/', { credentials: 'omit' }).catch(() => { throw new NoAnswer(); });
    sessionStorage.setItem(ANEW, 'yes'); // Once. Then it says what is wrong.
    location.reload();
    return new Promise(() => {});
  }
}

async function show() {
  if (!signedIn() || !frame) return;
  const mine = ++turn;
  const { name, rest, query } = route();
  view?.close?.();
  view = null;
  const { main, top } = frame;
  main.dataset.ready = 'false';
  main.dataset.view = name;
  unfold(false);
  const where = [name, ...rest].join('/');
  if (shown && shown !== where) scrollTo(0, 0);
  shown = where;
  for (const a of top.querySelectorAll('nav a')) a.toggleAttribute('aria-current', a.getAttribute('href') === `#/${under[name] || name}`);
  try {
    const { render } = await part(name);
    const next = await render({ rest, query, go: (hash) => { location.hash = hash; }, again: show });
    if (mine !== turn) { next.close?.(); return; }
    view = next;
    swap(main, next.el);
    main.dataset.ready = 'true';
  } catch (err) {
    if (mine !== turn) return;
    if (!(err instanceof NoAnswer)) console.error(err);
    swap(main, alarm(err.message), button('Try again', show));
  }
}

function leave(message) {
  stop();
  forgetRoot();
  forget();
  signedOut();
  leaveMesh();
  forgetPeople();
  view?.close?.();
  [view, frame] = [null, null];
  turn++;
  swap(document.body, signInPage(enter, message));
}

async function enter() {
  await ownSecret();
  await useRootCode().catch((err) => { if (!(err instanceof Refused)) throw err; }); // Without root the rest still works.
  import(`./views/${route().name}.js`).catch(() => {}); // While the station answers. show asks again and says what is wrong.
  await start();
  build();
  await show();
}

subscribe(() => {
  if (!frame) return;
  frame.bar.update();
  frame.stale.update();
  frame.root.update();
  frame.top.querySelector('.state').update();
  view?.update?.();
});
whenRootChanges(() => frame?.root.update());
addEventListener('keydown', (e) => { if (e.key === 'Escape') unfold(false); });
addEventListener('click', (e) => { if (!e.target.closest?.('.top')) unfold(false); });
whenLoginEnds(() => { signOut(); leave('This login has ended. Ask the owner for a new one.'); });
addEventListener('hashchange', () => {
  // The page is made anew for the login of the link, so nobody should click on the old one meanwhile.
  if (/[#&](sign-in|root)=/.test(location.hash)) { takeLink(); swap(document.body); enter().catch((err) => leave(err.message)); } else show();
});

const wrongCode = takeLink();
if (wrongCode) leave(wrongCode);
else if (signedIn()) enter().catch((err) => { if (signedIn()) leave(err.message); });
else leave();
