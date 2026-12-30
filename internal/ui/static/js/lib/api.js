// Talks to the station that served this page, and to nothing else. The login is kept in
// this origin's own storage and sent as a header. A cookie would also reach every other
// program that listens on this computer.

const KEY = 'aetherrf.login';
let secret = sessionStorage.getItem(KEY) || localStorage.getItem(KEY) || '';
let onEnd = () => {};

export class Refused extends Error {
  constructor(status, problem) {
    super(problem.detail || problem.title || `The station answered ${status}`);
    Object.assign(this, { status, code: problem.code, reason: problem.reason });
  }
}

// NoAnswer means that nobody knows whether the station got the request.
export class NoAnswer extends Error {
  constructor(text = 'The station does not answer.') { super(text); }
}

// One of the owner's other stations can be looked at instead of this one, in this tab. Then
// every read goes through this station, which has the login for it. Nothing can be changed there.
const AWAY = 'aetherrf.elsewhere';
let place = JSON.parse(sessionStorage.getItem(AWAY) || 'null');
export const away = () => place; // { id, name, home: the name of this station }, or null.

// visit shows another station, and nobody shows this one again. The page starts anew, so that
// nothing of the one stays on the screen of the other.
export function visit(to, hash = '#/station') {
  if (to) sessionStorage.setItem(AWAY, JSON.stringify(to)); else sessionStorage.removeItem(AWAY);
  history.replaceState(null, '', `/${hash}`);
  location.reload();
}

const through = (path, kind) => (place ? `/v1/stations/${place.id}/${kind}?${new URLSearchParams({ path })}` : path);
const readOnly = () => new Refused(403, { code: 'forbidden', detail: `This is ${place.name}. From here it can only be read.` });
const unreachable = (err) => (err.code === 'station_unreachable' ? new NoAnswer(err.message) : err);

export const signedIn = () => secret !== '';
export const whenLoginEnds = (f) => { onEnd = f; };

export function signIn(value, keep) {
  secret = value.trim();
  sessionStorage.setItem(KEY, secret);
  if (keep) localStorage.setItem(KEY, secret);
}

export function signOut() {
  secret = '';
  sessionStorage.removeItem(KEY);
  sessionStorage.removeItem(AWAY);
  localStorage.removeItem(KEY);
}

// begin asks for something that is not one JSON value.
async function begin(path, signal) {
  let response;
  try {
    response = await fetch(path, { headers: { Authorization: `Bearer ${secret}` }, credentials: 'omit', signal });
  } catch { throw new NoAnswer(); }
  if (response.ok) return response;
  if (response.status === 401 && secret) onEnd();
  throw new Refused(response.status, await response.json().catch(() => ({})));
}

// lines calls take with each JSON line of an answer that goes on. It returns when the
// station ends it, and throws NoAnswer if the connection breaks.
export async function lines(path, signal, take) {
  if (place) throw readOnly();
  const reader = (await begin(path, signal)).body.pipeThrough(new TextDecoderStream()).getReader();
  let rest = '';
  for (;;) {
    let part;
    try { part = await reader.read(); } catch { throw new NoAnswer(); }
    if (part.done) return;
    const found = (rest + part.value).split('\n');
    rest = found.pop();
    found.forEach((line) => take(JSON.parse(line)));
  }
}

// blob fetches a file, such as recorded sound, which a plain link could not sign in for.
export const blob = async (path) => {
  const response = await begin(through(path, 'file'), AbortSignal.timeout(300_000)).catch((err) => { throw unreachable(err); });
  try { return await response.blob(); } catch { throw new NoAnswer(); }
};

async function send(method, path, body, key) {
  const headers = { Authorization: `Bearer ${secret}` };
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  if (key) headers['Idempotency-Key'] = key;
  let response;
  let text;
  try {
    response = await fetch(path, { method, headers, body: body === undefined ? undefined : JSON.stringify(body), credentials: 'omit', signal: AbortSignal.timeout(20_000) });
    text = await response.text();
  } catch {
    throw new NoAnswer();
  }
  if (response.ok) return text ? JSON.parse(text) : null;
  let problem = {};
  try { problem = JSON.parse(text); } catch { /* Not from the station. The status says enough. */ }
  if (response.status === 401 && secret) onEnd();
  throw new Refused(response.status, problem);
}

const asked = (path, query) => {
  const q = new URLSearchParams(Object.entries(query || {}).filter(([, v]) => v !== undefined && v !== ''));
  return q.size ? `${path}?${q}` : path;
};
// home always asks this station, whichever one is shown.
export const home = (path, query) => send('GET', asked(path, query));
export const there = async (id, path, query) => {
  try { return (await home(`/v1/stations/${id}/read`, { path: asked(path, query) })).answer; } catch (err) { throw unreachable(err); }
};
export const get = (path, query) => (place ? there(place.id, path, query) : home(path, query));
const change = (method) => async (path, body, key) => {
  if (place) throw readOnly();
  return send(method, path, body, key);
};
export const post = change('POST');
export const replace = change('PUT');
export const remove = change('DELETE');

export const newKey = () => `ui-${[...crypto.getRandomValues(new Uint8Array(12))].map((b) => b.toString(16).padStart(2, '0')).join('')}`;

// pages collects a whole newest-first list, up to a limit.
export async function pages(path, query, field, most) {
  const out = [];
  let token;
  do {
    const page = await get(path, { ...query, limit: Math.min(query.limit || 1000, most - out.length), page_token: token });
    out.push(...page[field]);
    token = page.next_page_token;
  } while (token && out.length < most);
  return { items: out, more: Boolean(token) };
}
