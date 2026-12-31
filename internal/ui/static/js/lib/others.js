// Other people who may share where they are, from a link that opens on their own phone. The station
// sends it to nobody: the phone in the owner's hand does, after a tap.
import { get, post, remove } from './api.js';
import { mayKnow } from './us.js';

export const others = { people: [], door: 'none' };

export async function loadPeople() {
  if (mayKnow()) Object.assign(others, await get('/v1/people'));
}
export const add = (name, number) => post('/v1/admin/people', { name, ...(number && { number }) });
export const removePerson = (id) => remove(`/v1/admin/people/${id}`);
export const endLink = (id) => remove(`/v1/admin/people/${id}/link`);
export const makeLink = (id, from, minutes) => post(`/v1/admin/people/${id}/link`, { from, minutes });

// The picker belongs to the phone. It hands over only who was picked, and few browsers have it.
export const canPick = () => isSecureContext && 'contacts' in navigator && 'ContactsManager' in window;
export async function pick() {
  const picked = await navigator.contacts.select(['name', 'tel'], { multiple: true });
  return picked.map((c) => ({ number: plain(c.tel?.[0]), name: (c.name?.[0] || c.tel?.[0] || '').trim().slice(0, 60) })).filter((c) => c.name);
}
// plain is the number up to where something else begins, such as an extension.
export const plain = (number = '') => (number.trim().match(/^\+?[0-9 ().-]{3,30}/)?.[0] || '').trim();

export const long = [['15', '15 minutes'], ['60', '1 hour'], ['240', '4 hours'], ['1440', '24 hours']];
export const message = (from, minutes, url) => `${from} asks where you are, for ${long.find(([m]) => m === String(minutes))[1]}. This page explains it, and you can say yes or no: ${url}`;
// Both kinds of phones read this form.
export const texting = (number, text) => `sms:${(number || '').replace(/[^+0-9]/g, '')}?&body=${encodeURIComponent(text)}`;
export const signedOut = () => Object.assign(others, { people: [], door: 'none' });
