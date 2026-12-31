// “Devices”: the owner's phones, browsers and receivers in one list. What each may do, says and reports, asking it for
// less, and ending one that is lost.
import { h, region, swap } from '../lib/dom.js';
import { span, when } from '../lib/format.js';
import { get, post, replace } from '../lib/api.js';
import { can, isOwner, refresh, state } from '../lib/store.js';
import { addDevice } from './adddevice.js';
import { phoneAsks } from './phoneasks.js';
import { alarm, badge, button, card, confirm, facts, link, select, toggle } from './fields.js';

const AGAIN = 15_000;
const may = { report: ['', 'Reports only'], everyday: ['data', 'Everyday'], owner: ['good', 'Owner'] };
const kinds = { page: 'This page in a browser', app: 'App', program: 'Program' };
const names = { connection: 'connection', cellular: 'cell towers', wifi: 'Wi-Fi', bluetooth: 'Bluetooth', signal: 'signals', place: 'its place' };
const states = { on: 'on', off: 'off', cannot: 'cannot look now' };
const paces = [['', 'As often as it likes'], ['900', 'Every 15 minutes'], ['1800', 'Every 30 minutes'], ['3600', 'Every hour'], ['21600', 'Every 6 hours']];
const every = (seconds) => span(seconds * 1000);
const upper = (text) => text[0].toUpperCase() + text.slice(1);

// askedOf says in words what is asked of a device, or nothing.
export const askedOf = (a) => (a ? [a.paused && 'to report nothing', a.pace_seconds && `to report at most every ${every(a.pace_seconds)}`,
  a.off.length > 0 && `to leave out ${a.off.map((s) => names[s]).join(', ')}`].filter(Boolean).join(', and ') : '');

function asking(d, change) {
  if (!can('manage')) return null;
  if (!d.said) return h('p', { class: 'dim small' }, 'It has not said what it does, so it cannot be asked for less.');
  const { paused, off } = d.asked;
  const pace = String(d.asked.pace_seconds || '');
  const wish = (more) => change(d, { ...d.asked, ...more });
  return h('details', { open: Boolean(askedOf(d.asked)) }, h('summary', {}, 'Ask it for less'), h('div', { class: 'stack' },
    toggle('Report nothing', paused, (on) => wish({ paused: on })),
    select('Report at most', paces.some(([v]) => v === pace) ? paces : [...paces, [pace, `Every ${every(Number(pace))}`]], pace, (v) => change(d, { paused, off, ...(v && { pace_seconds: Number(v) }) })),
    d.said.senses.map(({ sense }) => toggle(`Leave out ${names[sense]}`, off.includes(sense), (on) => wish({ off: on ? [...off, sense] : off.filter((one) => one !== sense) }))),
    h('p', { class: 'dim small' }, 'It can only do less than its person chose there, and never more. The device says that you asked.')));
}

const knows = (d) => askedOf(d.asked) && h('p', { class: 'small', 'data-testid': 'knows' }, `Asked ${askedOf(d.asked)}. `,
  h('span', { class: 'soft' }, d.said_at > d.asked_at ? 'It knows.' : 'It does not know yet, and learns it with its next check.'));

function one(d, change, end, asks) {
  const own = d.client_id === state.me.client_id;
  const reported = d.sources.map((s) => s.last_report_at).filter(Boolean).sort().pop();
  return card({ is: 'station', 'data-testid': 'device' },
    h('header', {}, h('h2', {}, d.name), h('div', { class: 'actions tags' }, own && badge('', 'This login'), d.unlocked && badge('wait', 'Root unlocked'), badge(...may[d.may]))),
    d.code_expires_at ? h('p', { class: 'soft' }, `Nobody has used its code yet. It works until ${when(d.code_expires_at)}.`) : facts([
      ['Used', d.last_used_at ? when(d.last_used_at) : 'Not since the station started'], ['Reported', reported ? when(reported) : 'Nothing'],
      d.said && ['Is', `${kinds[d.said.kind]}${d.said.version ? ` ${d.said.version}` : ''}`],
      d.said && ['Now', d.said.paused ? 'Paused' : d.said.pace_seconds ? `Reports every ${every(d.said.pace_seconds)}` : 'Reports'],
      d.keys > 0 && ['Can unlock root', 'With its own key']]),
    d.said?.senses.length > 0 && h('p', { class: 'small soft' }, `${upper(d.said.senses.map((s) => `${names[s.sense]} ${states[s.state]}`).join(', '))}. It said so ${when(d.said_at)}.`),
    d.keys > 1 && h('p', { class: 'small' }, `It has ${d.keys} keys for root. An app that was installed again makes a new one, and its old one is of no use. `, h('a', { href: '#/settings/root' }, 'See them')),
    asks.show(d), knows(d), !d.code_expires_at && asking(d, change),
    isOwner() && !own && h('div', { class: 'actions' }, button('End its access', () => end(d), { tone: 'danger', 'aria-label': `End the access of ${d.name}` })));
}

export async function myDevices() {
  const asks = phoneAsks((f) => did(f));
  const load = async () => { const { devices } = await get('/v1/admin/device-logins'); await asks.load(devices); return devices; };
  let [list, asked, drawn, closed] = [await load(), Date.now(), 0, false];
  const problem = h('div', {});
  const again = async () => { asked = Date.now(); const got = await load(); if (!closed) { list = got; shown.update(); } };
  const did = async (f) => {
    swap(problem);
    try { await f(); await again(); } catch (err) { swap(problem, alarm(err.message)); drawn += 1; shown.update(); }
  };
  const change = (d, wish) => did(() => replace(`/v1/admin/device-logins/${d.client_id}/asked`, wish));
  const end = async (d) => {
    if (!await confirm(`End the access of ${d.name}?`, 'Its login, its key, its root and everything that it reported end at once. Your other devices stay. It comes back only with a new code.', 'End it now')) return;
    await did(async () => { await post(`/v1/admin/clients/${d.client_id}/revoke`); await refresh(); });
  };
  const shown = region({ class: 'stack' }, () => [list, drawn, asks.state()], () => (list.length ? list.map((d) => one(d, change, end, asks)) : h('p', { class: 'soft' }, 'No device has a login.')));
  const connect = isOwner() && addDevice({ phone: true });
  return {
    el: h('div', { class: 'split' }, h('div', { class: 'stack' }, connect && connect.el, problem, shown), h('div', { class: 'stack' },
      card({ is: 'know' }, h('h2', {}, 'You lost one?'), h('p', { class: 'soft' }, 'End its access here, from any other device. If root is on, the page asks for your fingerprint or a code first.')),
      card({ is: 'set' }, h('h2', {}, 'A receiver or program'), h('p', { class: 'soft' }, 'It gets its code on the map, under Sources, Add a device.'), h('div', { class: 'actions' }, link('#/map', 'Open the map', '', 'map'))),
      card({ is: 'know' }, h('h2', {}, 'What is not here'), h('p', { class: 'soft' }, 'Agents, and programs that only read, are under Access & agents. The station knows no number and no model of a device, only the name that you gave it.')))),
    update() { if (Date.now() - asked > AGAIN && !shown.contains(document.activeElement)) again().catch(() => {}); },
    close() { closed = true; asks.close(); if (connect) connect.close(); },
  };
}
