// Which aircraft were heard, and what each said about itself. What was not received says
// so, and is never shown as a zero or a dash that could be read as one.
import { h } from '../lib/dom.js';
import { clock, plural } from '../lib/format.js';

const kinds = {
  light: 'Light aircraft', small: 'Small aircraft', large: 'Large aircraft', high_vortex: 'Large, strong wake', heavy: 'Heavy aircraft', high_performance: 'High performance', rotorcraft: 'Helicopter',
  glider: 'Glider', lighter_than_air: 'Balloon or airship', parachutist: 'Parachutist', ultralight: 'Ultralight', drone: 'Drone', space: 'Spacecraft',
  emergency_vehicle: 'Emergency vehicle', service_vehicle: 'Airport vehicle', obstacle: 'Fixed obstacle',
};
const points = ['north', 'northeast', 'east', 'southeast', 'south', 'southwest', 'west', 'northwest'];
const whole = (n) => Math.round(n).toLocaleString('en-US');
const heading = (deg) => points[Math.round(deg / 45) % 8];
const climb = (fpm) => (Math.abs(fpm) < 200 ? 'level' : `${fpm > 0 ? 'climbing' : 'descending'} ${whole(Math.abs(fpm))} ft/min`);

const missing = () => h('span', { class: 'dim small' }, 'Not received');
const cell = (value, more) => h('td', {}, value ? h('span', { class: 'mono' }, value) : missing(), more && h('div', { class: 'dim small' }, more));

function row(a) {
  const height = a.altitude_ft !== undefined ? `${whole(a.altitude_ft)} ft` : a.on_ground ? 'On the ground' : '';
  return h('tr', {},
    h('td', {}, a.callsign ? h('strong', { class: 'mono' }, a.callsign) : missing(), h('div', { class: 'dim small' }, h('span', { class: 'mono' }, a.address), a.address_kind === 'other' && ' (not an aircraft’s own address)', a.category && ` · ${kinds[a.category] || a.category}`)),
    cell(height, a.vertical_rate_fpm !== undefined && climb(a.vertical_rate_fpm)),
    cell(a.ground_speed_kt !== undefined && `${whole(a.ground_speed_kt)} kt`, a.track_deg !== undefined && `to the ${heading(a.track_deg)}, ${whole(a.track_deg)}°`),
    cell(a.latitude !== undefined && `${a.latitude.toFixed(3)}, ${a.longitude.toFixed(3)}`, a.position_at && `at ${clock(a.position_at, true)}`),
    h('td', {}, h('span', { class: 'mono' }, clock(a.last_heard_at, true)), h('div', { class: 'dim small' }, plural(a.messages, 'message'))));
}

export const aircraftTable = (list) => h('div', { class: 'scroll' }, h('table', { class: 'wide', 'data-testid': 'aircraft' },
  h('thead', {}, h('tr', { class: 'label' }, ['Flight', 'Height', 'Speed', 'Position', 'Last heard'].map((t) => h('th', {}, t)))), h('tbody', {}, list.map(row))));

export const aircraftNote = () => h('p', { class: 'dim small' }, 'This is what each aircraft said about itself. The station cannot check whether it is true. Height is measured by air pressure, and is not the height above the ground.');
