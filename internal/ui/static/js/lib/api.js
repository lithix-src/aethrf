// Talks to the station that served this page, and to nothing else. The login is kept in
// this origin's own storage and sent as a header. A cookie would also reach every other
// program that listens on this computer.

const KEY = 'aetherrf.login';
let secret = sessionStorage.getItem(KEY) || localStorage.getItem(KEY) || '';
let onEnd = () => {};
let root = ''; // Proves that the owner holds this login. See root.js.
let onRootNeeded = async () => false;

export class Refused extends Error {
  constructor(status, problem) {
    super(problem.detail || problem.title || `The station answered ${status}`);
    Object.assign(this, { status, code: problem.code, reason: problem.reason });
  }
}

// NoAnswer means that nobody knows whether the station got the request.
export class NoAnswer extends Error {
  constructor() { super('The station does not answer.'); }
}

export const signedIn = () => secret !== '';
export const whenLoginEnds = (f) => { onEnd = f; };
export const rootToken = () => root;
export const setRootToken = (token) => { root = token; };
// f asks the person to prove it, and says whether they did. method is what the page tried.
export const whenRootNeeded = (f) => { onRootNeeded = f; };
const login = () => ({ Authorization: `Bearer ${secret}`, ...(root && { 'AetherRF-Root': root }) });

export function signIn(value, keep) {
  secret = value.trim();
  sessionStorage.setItem(KEY, secret);
  if (keep) localStorage.setItem(KEY, secret);
}

const ONCE = 'rfc_once_';
const NEXT = 'aetherrf.next';
const hex = (bytes) => [...bytes].map((b) => b.toString(16).padStart(2, '0')).join('');

// ownSecret swaps a code that works once for a secret that this browser makes. Only its hash goes to the station. The
// secret is kept before it is sent, so that a lost answer is no lost login.
export async function ownSecret() {
  if (!secret.startsWith(ONCE)) return;
  if (!crypto.subtle) throw new Error('This code works only over an encrypted connection. Open the address with https.');
  const next = sessionStorage.getItem(NEXT) || `rfc_${hex(crypto.getRandomValues(new Uint8Array(20)))}`;
  sessionStorage.setItem(NEXT, next);
  const body = JSON.stringify({ secret_sha256: hex(new Uint8Array(await crypto.subtle.digest('SHA-256', new TextEncoder().encode(next)))) });
  let response;
  try {
    response = await fetch('/v1/me/secret', { method: 'POST', headers: { Authorization: `Bearer ${secret}`, 'Content-Type': 'application/json' }, body, credentials: 'omit', signal: AbortSignal.timeout(20_000) });
  } catch { throw new NoAnswer(); }
  if (!response.ok) {
    sessionStorage.removeItem(NEXT);
    throw new Error(response.status === 410 && (await response.json()).code === 'code_used' ? 'This code was used before. If it was not you, end its login at once, under Settings, Access & agents. Then make a new code.'
      : response.status === 401 || response.status === 410 ? 'This code is over. It works for 15 minutes. Make a new one.' : `The station answered ${response.status}`);
  }
  signIn(next, localStorage.getItem(KEY) !== null);
  sessionStorage.removeItem(NEXT);
}

export function signOut() {
  root = '';
  secret = '';
  sessionStorage.removeItem(KEY);
  localStorage.removeItem(KEY);
}

// begin asks for something that is not one JSON value.
async function begin(path, signal) {
  let response;
  try {
    response = await fetch(path, { headers: login(), credentials: 'omit', signal });
  } catch { throw new NoAnswer(); }
  if (response.ok) return response;
  if (response.status === 401 && secret) onEnd();
  throw new Refused(response.status, await response.json().catch(() => ({})));
}

// lines calls take with each JSON line of an answer that goes on. It returns when the
// station ends it, and throws NoAnswer if the connection breaks.
export async function lines(path, signal, take) {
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
  const response = await begin(path, AbortSignal.timeout(300_000));
  try { return await response.blob(); } catch { throw new NoAnswer(); }
};

async function send(method, path, body, key, again = true) {
  const headers = login();
  const file = body instanceof Blob;
  if (body !== undefined) headers['Content-Type'] = file ? body.type : 'application/json';
  if (key) headers['Idempotency-Key'] = key;
  let response;
  let text;
  try {
    response = await fetch(path, { method, headers, body: body === undefined || file ? body : JSON.stringify(body), credentials: 'omit', signal: AbortSignal.timeout(file ? 30_000 : 20_000) });
    text = await response.text();
  } catch {
    throw new NoAnswer();
  }
  if (response.ok) return text ? JSON.parse(text) : null;
  let problem = {};
  try { problem = JSON.parse(text); } catch { /* Not from the station. The status says enough. */ }
  if (response.status === 401 && secret) onEnd();
  // Nothing was done, so the same request can be sent once more.
  if (problem.code === 'root_needed' && again && await onRootNeeded(method)) return send(method, path, body, key, false);
  throw new Refused(response.status, problem);
}

export const get = (path, query) => {
  const q = new URLSearchParams(Object.entries(query || {}).filter(([, v]) => v !== undefined && v !== ''));
  return send('GET', q.size ? `${path}?${q}` : path);
};
export const post = (path, body, key) => send('POST', path, body, key);
export const replace = (path, body) => send('PUT', path, body);
export const remove = (path) => send('DELETE', path);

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
