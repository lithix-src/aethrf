// Root: what an owner's login may do only after somebody proved who they are. The token for it stays in memory, so that
// whoever copies the browser's storage has none. Only the long one, made on the station's own computer, outlasts a reload.
import { get, post, rootToken, setRootToken, signedIn } from './api.js';

const KEY = 'aetherrf.root';
const LONG = 3600;
let until = 0; // By this computer's clock.
let timer = 0;
let code = ''; // From a link, until somebody has signed in.
const listeners = new Set();

const tell = () => listeners.forEach((f) => f());
export const whenRootChanges = (f) => { listeners.add(f); return () => listeners.delete(f); };
export const rootUntil = () => (rootToken() ? until : 0);

function hold(token, ends) {
  setRootToken(token);
  until = ends;
  clearTimeout(timer);
  if (token) timer = setTimeout(forgetRoot, Math.max(0, ends - Date.now()));
  tell();
}

export function forgetRoot() {
  sessionStorage.removeItem(KEY);
  hold('', 0);
}

const kept = JSON.parse(sessionStorage.getItem(KEY) || 'null');
if (kept && kept.until > Date.now()) hold(kept.token, kept.until);

export const rootState = () => get('/v1/root', { at: location.origin });

async function prove(proof) {
  const got = await post('/v1/root/unlock', proof);
  const ends = Date.now() + got.expires_in_seconds * 1000;
  if (got.expires_in_seconds > LONG) sessionStorage.setItem(KEY, JSON.stringify({ token: got.token, until: ends }));
  hold(got.token, ends);
}

export const unlockWithCode = (text) => prove({ way: 'code', code: text.trim() });

// The browser's own dialog says only that something went wrong, so the page says what to do.
const refused = (err) => { throw err.name === 'NotAllowedError' || err.name === 'AbortError' ? new Error('It was cancelled, or took too long. Nothing changed.') : err; };

export const hasPasskeys = () => Boolean(window.PublicKeyCredential?.parseRequestOptionsFromJSON);

export async function unlockWithPasskey() {
  const asked = await post('/v1/root/challenge', { purpose: 'unlock' });
  if (!asked.passkey) throw new Error('This browser has no fingerprint for root at this address. Use a code.');
  const credential = await navigator.credentials.get({ publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(asked.passkey) }).catch(refused);
  await prove({ way: 'passkey', challenge_id: asked.challenge_id, credential: credential.toJSON() });
}

export async function addPasskey(name) {
  const asked = await post('/v1/root/challenge', { purpose: 'enroll' });
  if (!asked.passkey) throw new Error('A browser can have no fingerprint at this address.');
  const credential = await navigator.credentials.create({ publicKey: PublicKeyCredential.parseCreationOptionsFromJSON(asked.passkey) }).catch(refused);
  return post('/v1/admin/root/keys', { kind: 'passkey', name, challenge_id: asked.challenge_id, credential: credential.toJSON() });
}

export async function lockRoot() {
  try { await post('/v1/root/lock'); } finally { forgetRoot(); }
}

// takeRootCode keeps the code of a link, and useRootCode proves root with it once somebody is signed in.
export function takeRootCode(text) { code = text; }
export async function useRootCode() {
  const mine = code;
  code = '';
  if (mine && signedIn()) await unlockWithCode(mine);
}
