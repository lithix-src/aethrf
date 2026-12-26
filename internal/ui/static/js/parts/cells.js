// Table cells that every kind of message shares. What was not received says so, and is never
// shown as a zero or a dash that could be read as one.
import { h } from '../lib/dom.js';
import { clock, plural } from '../lib/format.js';

const points = ['north', 'northeast', 'east', 'southeast', 'south', 'southwest', 'west', 'northwest'];
export const compass = (deg) => points[Math.round(deg / 45) % 8];
export const whole = (n) => Math.round(n).toLocaleString('en-US');

export const missing = () => h('span', { class: 'dim small' }, 'Not received');
export const cell = (value, more) => h('td', {}, value ? h('span', { class: 'mono' }, value) : missing(), more && h('div', { class: 'dim small' }, more));
export const placeCell = (a) => cell(a.latitude !== undefined && `${a.latitude.toFixed(3)}, ${a.longitude.toFixed(3)}`, a.position_at && `at ${clock(a.position_at, true)}`);
export const clockOf = (a) => h('td', {}, h('span', { class: 'mono' }, clock(a.last_heard_at, true)), h('div', { class: 'dim small' }, plural(a.messages, 'message')));
