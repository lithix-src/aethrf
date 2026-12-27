// What was read from wireless sensors and remotes. They come in together, and are shown in
// tables of their own, because a temperature and the press of a car key have nothing in common.
import { h } from '../lib/dom.js';
import { clock, db, plural } from '../lib/format.js';
import { badge } from './fields.js';
import { clockOf, compass, missing } from './cells.js';

const kinds = {
  thermometer: 'Thermometer', weather: 'Weather station', soil: 'Soil sensor', air: 'Air quality sensor', tank: 'Tank level sensor', energy: 'Power meter', meter: 'Utility meter', tire: 'Tire pressure sensor',
  leak: 'Water leak sensor', smoke: 'Smoke detector', door: 'Door or window sensor', security: 'Alarm system sensor', car_key: 'Car key', garage_remote: 'Garage or gate remote', switch_remote: 'Light or outlet remote',
  doorbell: 'Doorbell', tv_remote: 'TV remote', alarm_remote: 'Alarm system remote', remote: 'Remote', unknown: 'Not recognized',
};
export const kindOf = (d) => kinds[d.kind] || d.kind;

const quantities = {
  temperature: 'Temperature', set_temperature: 'Set to', humidity: 'Humidity', wind_speed: 'Wind', wind_gust: 'Gusts', wind_direction: 'Wind from', rain: 'Rain so far', rain_rate: 'Rain now', pressure: 'Pressure', light: 'Light', uv_index: 'UV index',
  lightning_strikes: 'Lightning strikes', moisture: 'Moisture', depth: 'Depth', co2: 'CO₂', pm2_5: 'Fine dust, PM2.5', pm10: 'Dust, PM10', power: 'Power', energy: 'Energy', current: 'Current', voltage: 'Voltage', volume: 'Volume', consumption: 'Meter reading, without a unit', battery: 'Battery',
};
const states = {
  battery_low: ['Battery low', 'warn'], open: ['Open', 'data'], closed: ['Closed', ''], motion: ['Motion', 'data'], tampered: ['Tampered with', 'warn'], leak: ['Water', 'bad'], dry: ['Dry', ''], smoke: ['Smoke', 'bad'], carbon_monoxide: ['Carbon monoxide', 'bad'], alarm: ['Alarm', 'bad'], test: ['Test', ''],
};

const measured = (v) => (v.quantity === 'wind_direction' ? compass(v.value) : `${v.value.toLocaleString('en-US')}${v.unit ? ` ${v.unit}` : ''}`);
const said = (d) => h('div', { class: 'actions tags' }, (d.states || []).map((s) => badge(...(states[s] ? [states[s][1], states[s][0]] : ['', s]))));
const small = (...text) => h('div', { class: 'dim small' }, text);

const sensorRow = (d) => [
  h('td', {}, h('strong', {}, kindOf(d)), small(d.model, d.id && [' · ', h('span', { class: 'mono' }, d.id)], d.channel && ` · channel ${d.channel}`)),
  h('td', {}, d.values?.length ? d.values.map((v) => h('div', {}, h('span', { class: 'soft small' }, `${quantities[v.quantity] || v.quantity}${v.number ? ` ${v.number}` : ''} `), h('span', { class: 'mono' }, measured(v)))) : !d.states && missing(), said(d)),
  h('td', {}, d.checked ? badge('good', 'Checked') : badge('', 'Less sure'), small(d.withheld && 'Its number is left out')), clockOf(d)];

const codes = { fixed: ['Same every time', 'Fixed code. Older or simpler remotes'], rolling: ['Changes every time', 'Rolling code'], unknown: ['Not known if it changes', ''] };

const remoteRow = (d) => [
  h('td', {}, h('strong', {}, d.name || kindOf(d)), ' ', d.registered_id && badge('good', 'Yours'), small(d.name && `${kindOf(d)} · `, d.model), said(d)),
  h('td', {}, d.button ? h('span', { class: 'mono' }, d.button) : h('span', { class: 'dim small' }, 'Not said')),
  h('td', {}, (codes[d.code_type] || codes.unknown)[0], small(d.withheld ? 'The code is not kept' : d.registered_id ? 'You registered it' : 'It sends no number of its own')),
  h('td', {}, plural(d.messages, 'time'), small(`Strength ${db(d.level_db)}`)), h('td', { class: 'mono' }, clock(d.last_heard_at, true))];

const otherRow = (d) => [
  h('td', {}, d.name ? h('strong', {}, d.name) : 'Not recognized', ' ', d.registered_id && badge('good', 'Yours'), small(`Looks like ${d.model}, which is only a guess`)),
  h('td', {}, plural(d.messages, 'time'), small(`Strength ${db(d.level_db)}`)), h('td', { class: 'mono' }, clock(d.last_heard_at, true))];

const groups = [
  { id: 'sensor', title: 'Sensors', one: 'sensor', many: 'sensors', tone: 'data', about: 'They measure or watch something, and send it by themselves.', columns: ['What it is', 'What it says', 'How sure', 'Last heard'], row: sensorRow },
  { id: 'remote', title: 'Remotes', one: 'remote', many: 'remotes', tone: 'warn', about: 'Someone pressed a button: car keys, garage doors, light switches, doorbells.', columns: ['What it is', 'Button', 'Its code', 'Pressed', 'Last heard'], row: remoteRow },
  { id: 'other', title: 'Not recognized', one: 'not recognized', many: 'not recognized', tone: '', about: 'Something was sent, and nobody can say by what. Many cheap remotes and sensors end up here.', columns: ['What it is', 'Heard', 'Last heard'], row: otherRow },
];

export const devices = {
  title: 'Sensors and remotes', many: 'sensors and remotes', none: 'No sensor or remote heard', live: 'Sensors and remotes heard in the last 10 minutes',
  shows: 'Shows which wireless sensors and remotes are near, and what the sensors measure.',
  hint: 'None yet. That does not mean that none is near: many sensors send only once a minute, and a remote sends only while someone presses it.',
  groups,
  tags: (n) => groups.filter((g) => n?.[g.id]).map((g) => badge(g.tone, `${n[g.id]} ${n[g.id] === 1 ? g.one : g.many}`)),
  count: (n) => groups.filter((g) => n?.[g.id]).map((g) => `${n[g.id]} ${n[g.id] === 1 ? g.one : g.many}`).join(', '),
  note: 'This is what each device said about itself. The station cannot check whether it is true. It never keeps or shows the code of a remote, because that opens what the remote belongs to. An owner can register a remote of their own in Settings.',
  meaning: [
    ['What it is', 'The name below it comes from the decoder (rtl_433). Other brands often use the same messages, so yours may have another name on it.'],
    ['What it says', 'The last value of each kind that arrived, and what the sensor reported about itself.'],
    ['Button', 'The name or number that the remote sends. What it does is up to the owner’s setup.'],
    ['Its code', 'A code that is the same every time can be copied by anyone who receives it once. One that changes every time cannot be used again. Knowing this about your own remotes is worth something.'],
    ['Strength', 'Relative to the most that the receiver can take. Closer to 0 is stronger, and often nearer.'],
  ],
  sure: '“Checked” means that a checksum in the message was right, which hardly ever happens by chance. A sensor without one is listed after at least two messages, and a known remote after one press. Whether what they say is true, only the sender knows. “Not received” is never a zero.',
};
