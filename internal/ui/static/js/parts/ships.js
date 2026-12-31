// What the columns of a ship say.
import { h } from '../lib/dom.js';
import { cell, clockOf, compass, missing, placeCell, whole } from './cells.js';

const kinds = {
  class_a: 'Ship', class_b: 'Boat', base_station: 'Station on land', aid_to_navigation: 'Buoy or beacon', rescue_aircraft: 'Rescue aircraft', emergency_device: 'Emergency beacon, or a test of one',
};
const categories = {
  wing_in_ground: 'Ground-effect craft', fishing: 'Fishing', towing: 'Towing', dredging: 'Dredging', diving: 'Diving', military: 'Military', sailing: 'Sailing', pleasure_craft: 'Pleasure craft', high_speed: 'High-speed craft',
  pilot: 'Pilot', search_and_rescue: 'Search and rescue', tug: 'Tug', port_tender: 'Port tender', anti_pollution: 'Anti-pollution', law_enforcement: 'Law enforcement', medical: 'Medical', passenger: 'Passenger', cargo: 'Cargo', tanker: 'Tanker', other: 'Other',
};
const statuses = {
  under_way_engine: 'under way', at_anchor: 'at anchor', not_under_command: 'cannot steer', restricted_manoeuvrability: 'cannot easily turn', constrained_by_draught: 'needs deep water', moored: 'moored', aground: 'aground',
  fishing: 'fishing', under_way_sailing: 'sailing', emergency_active: 'emergency beacon on',
};
const size = (s) => [s.length_m && `${s.length_m} m long`, s.beam_m && `${s.beam_m} m wide`, s.draught_m && `${s.draught_m} m deep`].filter(Boolean).join(', ');

export const ships = {
  title: 'Ships', many: 'ships', none: 'No ship heard', live: 'Ships heard in the last 10 minutes',
  shows: 'Shows which ships are near, and what they say about themselves.',
  hint: 'None yet. That does not mean that none is near: a ship at anchor sends only every 3 minutes, and the antenna needs a clear view of the water.',
  columns: ['Name', 'Kind', 'Speed', 'Destination', 'Position', 'Last heard'],
  // How one is drawn on the map. A ship that lies still has no direction of movement, and only some send where the bow points.
  place: {
    name: (s) => s.name || s.mmsi, fresh: 600_000,
    direction: (s) => s.heading_deg ?? (s.speed_kt > 0.5 ? s.course_deg : undefined),
    shape: (s, turn) => (['class_a', 'class_b'].includes(s.kind) ? (turn === undefined ? 'dot' : 'boat') : s.kind === 'rescue_aircraft' && turn !== undefined ? 'plane' : 'fixed'),
  },
  brief: (s) => [s.category ? categories[s.category] || s.category : kinds[s.kind] || s.kind, s.status && statuses[s.status], s.speed_kt > 0.5 && `${s.speed_kt} kt`, s.destination && `to ${s.destination}`].filter(Boolean).join(', '),
  row: (s) => [
    h('td', {}, s.name ? h('strong', {}, s.name) : missing(), h('div', { class: 'dim small' }, h('span', { class: 'mono' }, s.mmsi), s.callsign && ` · ${s.callsign}`)),
    h('td', {}, [kinds[s.kind] || s.kind, s.category && (categories[s.category] || s.category).toLowerCase()].filter(Boolean).join(', '), s.virtual && ', only on charts', h('div', { class: 'dim small' }, size(s))),
    cell(s.speed_kt !== undefined && `${s.speed_kt} kt`, [s.status && statuses[s.status], s.speed_kt > 0.5 && s.course_deg !== undefined && `to the ${compass(s.course_deg)}, ${whole(s.course_deg)}°`].filter(Boolean).join(', ')),
    h('td', {}, s.destination || missing()), placeCell(s), clockOf(s)],
  note: 'This is what each ship said about itself. The station cannot check whether it is true. Status, depth and destination are set by hand on board, and are often out of date.',
  meaning: [
    ['Name', 'As it was typed in on board. Below it are the number of the sender (MMSI) and its call sign. Names come only every 6 minutes, so they are often missing at first.'],
    ['Kind', 'Ship is the equipment that large ships must have, and boat the simpler one. Buoys, stations on land and emergency beacons use the same system. A beacon is also heard when someone tests one, so it never proves an emergency.'],
    ['Speed', 'Over the ground, in knots, with the direction in which it moves and what the crew set as its status.'],
    ['Destination', 'What the crew typed in. Often out of date.'],
    ['Position', 'Where it was at the time below. It may have moved since.'],
  ],
};
