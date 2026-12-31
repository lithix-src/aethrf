// Made-up aircraft and ships over the North Sea, for tests and pictures that need more than two. None ever existed.
const names = ['DEMO101', 'DEMO22A', 'DEMO340', 'DEMO417', 'DEMO56', 'DEMO608', 'DEMO7C', 'DEMO815', 'DEMO93', 'DEMO104', 'DEMO118', 'DEMO129'];
const boats = [['DEMO TRADER', 'cargo', 'ROTTERDAM'], ['DEMO TIDE', 'tanker', 'ANTWERP'], ['DEMO FERRY', 'passenger', 'HARWICH'], ['DEMO TUG', 'tug', '']];
const ago = (seconds) => new Date(Date.now() - seconds * 1000).toISOString();

const plane = (name, i) => ({ kind: 'aircraft', observation_id: 'obs_made_up', aircraft: {
  address: (0xa00000 + i).toString(16), address_kind: 'icao', callsign: name, category: i % 3 ? 'large' : 'heavy', altitude_ft: 9000 + i * 2600, vertical_rate_fpm: [0, 1200, -900][i % 3], ground_speed_kt: 250 + i * 18, track_deg: (i * 67) % 360,
  latitude: 51.7 + ((i * 37) % 17) / 10, longitude: 1.9 + ((i * 53) % 29) / 10, position_at: ago(4 + i * 11), messages: 20 + i, first_heard_at: ago(600), last_heard_at: ago(2 + i * 11), level_db: -25 } });
const boat = ([name, category, destination], i) => ({ kind: 'ships', observation_id: 'obs_made_up', ship: {
  mmsi: String(200000001 + i), kind: 'class_a', name, category, status: 'under_way_engine', speed_kt: 9.5 + i, course_deg: 80 + i * 50, heading_deg: 80 + i * 50, ...(destination && { destination }),
  latitude: 51.95 + i * 0.22, longitude: 2.6 + i * 0.35, position_at: ago(40 + i * 300), messages: 9, first_heard_at: ago(3000), last_heard_at: ago(30 + i * 300), level_db: -30 } });

// busy answers the page's question for positions with these. `also` adds others.
exports.busy = (page, { planes = names.length, also = () => [] } = {}) => page.route('**/v1/positions*', (route) => {
  const wanted = new URL(route.request().url()).searchParams.get('kind');
  const positions = [...also(), ...names.slice(0, planes).map(plane), ...boats.map(boat)].filter((p) => !wanted || p.kind === wanted);
  const looked = (kind, more) => { const n = positions.filter((p) => p.kind === kind).length; return { records: 2, last_ended_at: ago(3), senders: n + more, with_position: n }; };
  route.fulfill({ json: { from: ago(3600), to: ago(0), looked: { aircraft: looked('aircraft', 3), ships: looked('ships', 0) }, omitted: 0, positions } });
});
exports.plane = plane;
