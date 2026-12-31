// The page that a link opens on someone else's phone. It says who asks, asks for a yes, shares the
// phone's location while it is in sight, and stops. It loads nothing from anywhere else.
const KEY = 'aetherrf.share';
const secret = location.hash.slice(1);
const main = document.querySelector('#main');
const EVERY = 60_000;
const SOONEST = 15_000;

const stored = () => { try { return JSON.parse(localStorage.getItem(KEY)) || {}; } catch { return {}; } };
let key = stored().secret === secret ? stored().key : '';
let watcher = null;
let last = 0;
let size = 0.01; // Degrees: about 1 km.
let shown = null;

function el(tag, props, ...children) {
  const one = Object.assign(document.createElement(tag), props);
  one.append(...children.filter(Boolean));
  return one;
}
const draw = (...parts) => main.replaceChildren(...parts.filter(Boolean));
const clock = (t) => new Date(t).toLocaleString([], { dateStyle: new Date(t).toDateString() === new Date().toDateString() ? undefined : 'medium', timeStyle: 'short' });
const long = (minutes) => (minutes === 60 ? '1 hour' : minutes > 60 ? `${minutes / 60} hours` : `${minutes} minutes`);

class Gone extends Error {}
async function call(method, body) {
  const response = await fetch('/share/link', { method, headers: { Authorization: `Bearer ${key || secret}` }, body: body && JSON.stringify(body), credentials: 'omit', signal: AbortSignal.timeout(20_000) });
  if (response.status === 404) throw new Gone();
  if (!response.ok) throw new Error('The station did not take it.');
  return response.status === 204 ? null : response.json();
}

function finished(title, text) {
  if (watcher !== null) navigator.geolocation.clearWatch(watcher);
  watcher = null;
  localStorage.removeItem(KEY);
  draw(el('h1', { textContent: title }), el('p', { textContent: text }));
}
const over = () => finished('This link does not work any more', 'Nothing is shared. Its time may be over, it was ended, or another phone uses it. You can close this page.');

function rounded({ latitude, longitude, accuracy }) {
  if (!size) return { latitude, longitude, accuracy_m: accuracy };
  const step = (n, by) => Number((Math.round(n / by) * by).toFixed(5));
  const lat = step(latitude, size);
  const lon = Math.max(-180, Math.min(180, step(longitude, size / Math.max(0.05, Math.cos((lat * Math.PI) / 180)))));
  return { latitude: lat, longitude: lon, accuracy_m: Math.ceil(accuracy + size * 79_000) };
}

const reasons = { 1: 'Your browser did not allow it. If you do want to share, allow the location for this page and try again.', 2: 'This phone cannot tell where it is at the moment.', 3: 'This phone did not find out where it is in time. Try again.' };
const position = () => new Promise((resolve, reject) => { navigator.geolocation.getCurrentPosition(resolve, (e) => reject(new Error(reasons[e.code])), { enableHighAccuracy: size === 0, timeout: 30_000 }); });

async function tell({ coords }, status) {
  if (Date.now() - last < SOONEST) return;
  last = Date.now();
  try {
    await call('PUT', rounded(coords));
    status.textContent = `Last sent at ${clock(Date.now())}.`;
  } catch (err) {
    if (err instanceof Gone) over(); else status.textContent = 'The station cannot be reached at the moment. Trying again.';
  }
}

function sharing(endsAt) {
  const status = el('p', { className: 'small', textContent: 'Finding out where this phone is.' });
  const stop = el('button', { type: 'button', className: 'stop', textContent: 'Stop sharing', onclick: async () => {
    stop.disabled = true;
    try { await call('DELETE'); } catch (err) {
      if (!(err instanceof Gone)) { stop.disabled = false; status.textContent = 'The station cannot be reached, so it still has your last location. Press Stop again. Without it, the station forgets at the time above.'; return; }
    }
    finished('You stopped sharing', `${shown.from} does not see where you are any more, and the station forgot it. You can close this page.`);
  } });
  draw(el('p', { className: 'on', textContent: 'Sharing is on' }), el('h1', { textContent: `${shown.from} sees where you are until ${clock(endsAt)}` }), status, stop,
    el('p', { className: 'small', textContent: 'It pauses while this page is out of sight or the screen is off. The station then shows your last place, with its time.' }));
  let latest = null;
  watcher = navigator.geolocation.watchPosition((at) => { latest = at; tell(at, status); }, (e) => { status.textContent = reasons[e.code]; }, { enableHighAccuracy: size === 0, maximumAge: 10_000 });
  const again = setInterval(() => {
    if (watcher === null) clearInterval(again);
    else if (Date.now() >= Date.parse(endsAt)) over();
    else if (latest && !document.hidden && Date.now() - last >= EVERY) tell(latest, status);
  }, 5_000);
}

function question(problem) {
  const exact = el('select', { onchange: () => { size = Number(exact.value); } }, ...[[0.01, 'To about 1 km'], [0, 'As exact as it can'], [0.1, 'To about 10 km']].map(([value, textContent]) => el('option', { value, textContent, selected: value === size })));
  const yes = el('button', { type: 'button', className: 'yes', textContent: 'Share my location', onclick: async () => {
    yes.disabled = no.disabled = true;
    try {
      const at = await position(); // First, so that a phone that refuses has agreed to nothing.
      const agreed = await call('POST');
      key = agreed.key;
      localStorage.setItem(KEY, JSON.stringify({ secret, key, size }));
      await call('PUT', rounded(at.coords));
      sharing(agreed.ends_at);
    } catch (err) { if (err instanceof Gone) over(); else if (key) start(); else question(err.message); }
  } });
  const no = el('button', { type: 'button', textContent: 'No, thanks', onclick: async () => {
    try { await call('DELETE'); } catch { /* It goes stale by itself. */ }
    finished('Nothing was shared', 'The link does not work any more. You can close this page.');
  } });
  draw(el('h1', { textContent: `${shown.from} asks where you are` }), problem && el('p', { className: 'alarm', role: 'alert', textContent: problem }),
    el('ul', {}, ...[`If you agree, ${shown.from} and the others who use this station see your location for ${long(shown.minutes)}, and so does its own assistant.`,
      'Only the last place is kept, on the computer of the station. It is forgotten when you stop or the time is over.',
      'You can stop at any time on this page. It shows while it is on.', 'Do you not know who this is? Then do not agree.'].map((textContent) => el('li', { textContent }))),
    el('label', {}, 'How exact', exact), yes, no);
}

async function start() {
  if (!secret) { over(); return; }
  if (!('geolocation' in navigator)) { finished('This browser cannot share a location', 'Open the link in another browser.'); return; }
  try {
    shown = await call('GET');
    if (shown.state === 'sharing') { size = stored().size ?? size; sharing(shown.ends_at); } else question();
  } catch (err) {
    if (err instanceof Gone) over(); else draw(el('h1', { textContent: 'The station does not answer' }), el('button', { type: 'button', textContent: 'Try again', onclick: start }));
  }
}
addEventListener('hashchange', () => location.reload());
start();
