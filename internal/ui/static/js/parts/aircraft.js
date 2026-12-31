// What the columns of an aircraft say.
import { h } from '../lib/dom.js';
import { cell, clockOf, compass, missing, placeCell, whole } from './cells.js';

const kinds = {
  light: 'Light aircraft', small: 'Small aircraft', large: 'Large aircraft', high_vortex: 'Large, strong wake', heavy: 'Heavy aircraft', high_performance: 'High performance', rotorcraft: 'Helicopter',
  glider: 'Glider', lighter_than_air: 'Balloon or airship', parachutist: 'Parachutist', ultralight: 'Ultralight', drone: 'Drone', space: 'Spacecraft',
  emergency_vehicle: 'Emergency vehicle', service_vehicle: 'Airport vehicle', obstacle: 'Fixed obstacle',
};
const climb = (fpm) => (Math.abs(fpm) < 200 ? 'level' : `${fpm > 0 ? 'climbing' : 'descending'} ${whole(Math.abs(fpm))} ft/min`);

export const aircraft = {
  title: 'Aircraft', many: 'aircraft', none: 'No aircraft heard', live: 'Aircraft heard in the last minute',
  shows: 'Shows which aircraft are near, and what they say about themselves.',
  hint: 'None yet. That does not mean that none is near: the antenna needs a clear view of the sky, best at a window or outside.',
  columns: ['Flight', 'Height', 'Speed', 'Position', 'Last heard'],
  // How one is drawn on the map. fresh is for how long a position counts as new.
  place: { name: (a) => a.callsign || a.address, direction: (a) => a.track_deg, shape: (a, turn) => (turn === undefined ? 'dot' : 'plane'), fresh: 60_000 },
  // What one does, in a few words, for a list beside the map. Only what it sent.
  brief: (a) => [a.on_ground ? 'on the ground' : a.altitude_ft !== undefined && `${whole(a.altitude_ft)} ft`, a.vertical_rate_fpm !== undefined && climb(a.vertical_rate_fpm).replace(/ [\d,]+ ft\/min$/, ''),
    [a.ground_speed_kt !== undefined && `${whole(a.ground_speed_kt)} kt`, a.track_deg !== undefined && compass(a.track_deg)].filter(Boolean).join(' ')].filter(Boolean).join(', ') || 'Said only where it was',
  row(a) {
    const height = a.altitude_ft !== undefined ? `${whole(a.altitude_ft)} ft` : a.on_ground ? 'On the ground' : '';
    return [
      h('td', {}, a.callsign ? h('strong', { class: 'mono' }, a.callsign) : missing(), h('div', { class: 'dim small' }, h('span', { class: 'mono' }, a.address), a.address_kind === 'other' && ' (not an aircraft’s own address)', a.category && ` · ${kinds[a.category] || a.category}`)),
      cell(height, a.vertical_rate_fpm !== undefined && climb(a.vertical_rate_fpm)),
      cell(a.ground_speed_kt !== undefined && `${whole(a.ground_speed_kt)} kt`, a.track_deg !== undefined && `to the ${compass(a.track_deg)}, ${whole(a.track_deg)}°`),
      placeCell(a), clockOf(a)];
  },
  note: 'This is what each aircraft said about itself. The station cannot check whether it is true. Height is measured by air pressure, and is not the height above the ground.',
  meaning: [
    ['Flight', 'What the crew entered, often the flight number. Below it are the address of the transmitter and the kind of aircraft.'],
    ['Height', 'By air pressure, as pilots use it. Not the height above the ground.'],
    ['Speed', 'Over the ground, in knots, and the direction in which it moves.'],
    ['Position', 'Where it was at the time below. It has moved since.'],
  ],
};
