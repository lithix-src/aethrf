// “Add a device”: an owner makes the login of something that reports to the mesh, and hands it over with a code that
// works once. The device then makes a secret of its own, so nothing on this screen is worth keeping.
import { slug } from '../lib/agents.js';
import { h, region, s, swap, ticking } from '../lib/dom.js';
import { get, post } from '../lib/api.js';
import { countdown } from '../lib/format.js';
import { now, state } from '../lib/store.js';
import { pick as picks } from './access.js';
import { alarm, button, card, copy, link, note, select } from './fields.js';

const LOOK = 3_000;
const QUIET = 4; // The free border that a camera needs.

export function drawn(rows) {
  const size = rows.length + 2 * QUIET;
  const d = rows.flatMap((row, y) => [...row].map((c, x) => (c === '1' ? `M${x + QUIET} ${y + QUIET}h1v1h-1z` : ''))).join('');
  return s('svg', { viewBox: `0 0 ${size} ${size}`, class: 'qr', role: 'img', 'aria-label': 'Code to scan', 'shape-rendering': 'crispEdges' }, s('rect', { width: size, height: size, fill: '#fff' }), s('path', { d, fill: '#000' }));
}

// What a device may do. None of it is an owner's, and one login is for one device.
const rights = {
  report: { scopes: ['report'], profiles: () => [] },
  view: { scopes: ['report', 'observe', 'locate'], profiles: () => [] },
  control: { scopes: ['report', 'observe', 'locate', 'submit', 'cancel', 'live', 'discuss'], profiles: () => [...state.profiles.map((p) => p.id), 'finder'] },
};
const offered = [['report', 'Report only', 'Say what it finds. It reads nothing.'], ['view', 'Report and view', 'Also see what the station and others found, with places.'],
  ['control', 'Report, view and control', 'Also scan, listen, watch, go live and ask the local agent.']];

const hostOf = (url) => new URL(url).host;

const wayIn = () => state.config.network.direct || state.config.network.addresses?.length > 0;

// addDevice is folded on the map. For the app on a phone it is a card, and says first if no phone reaches the station.
export function addDevice({ phone = false } = {}) {
  let [timer, closed] = [0, false];
  const name = h('input', { type: 'text', required: true, maxlength: 40, autocomplete: 'off', placeholder: phone ? 'My phone' : 'Garden receiver' });
  let may = phone ? 'view' : 'report';
  const body = h('div', { class: 'stack' });

  const form = h('form', { class: 'stack', onsubmit: async (e) => {
    e.preventDefault();
    const problem = form.querySelector('.problem');
    swap(problem);
    try {
      const made = await post('/v1/admin/clients', { name: slug(name.value), kind: 'standalone', scopes: rights[may].scopes, profiles: rights[may].profiles(), one_time: true });
      if (!closed) show(made);
    } catch (err) { swap(problem, alarm(err.message)); }
  } }, h('p', { class: 'soft' }, phone ? 'For the Android app. It gets a code to scan with the app, or a link to paste there.' : 'For an app or a program of yours that reports what it finds. It gets a login of its own, and never an owner’s. A phone that only uses this page does not need it.'),
  h('label', { class: 'field' }, h('span', {}, 'What is it called?'), name),
  h('p', { class: 'label' }, 'What it may do'), picks('device-rights', offered, may, (v) => { may = v; }),
  h('div', { class: 'problem' }), h('div', { class: 'actions' }, h('button', { class: 'button primary' }, 'Make a code')));

  const again = () => { clearTimeout(timer); name.value = ''; swap(body, form); };

  function show(made) {
    const until = Date.parse(made.code_until);
    const cancel = async () => { again(); await post(`/v1/admin/clients/${made.id}/revoke`).catch(() => {}); };
    const picture = h('div', { class: 'stack' });
    const pick = (i) => { const one = made.links[Number(i)]; swap(picture, drawn(one.qr), h('details', { open: phone }, h('summary', {}, phone ? 'The link' : 'As text'), h('div', { class: 'secret' }, one.url), h('div', { class: 'actions' }, copy(() => one.url)))); };
    if (made.links.length) pick(0);
    const left = region({}, () => [now() < until], () => h('p', { class: 'soft small' }, 'It works once, for ', ticking(() => countdown(until - now())), '.'));
    left.update();
    swap(body, h('div', { class: 'stack', 'data-testid': 'device-code' }, h('p', {}, phone ? 'Scan this inside the app on ' : 'Scan this with ', h('strong', {}, made.name), phone ? ', not with the phone’s camera. Or paste the link there.' : '.'),
      made.links.length > 1 && select('It reaches the station at', made.links.map((one, i) => [String(i), hostOf(one.url)]), '0', pick),
      made.links.length ? picture : [note('No other device reaches the station yet', 'Turn on an encrypted way in first. On this computer a program can use the code itself:', '', 'info'), h('div', { class: 'secret' }, made.secret), h('div', { class: 'actions' }, copy(() => made.secret), link('#/settings/phone', 'Ways in', '', 'link'))],
      left, h('div', { class: 'actions' }, button('Cancel', cancel))));
    const look = async () => {
      if (closed) return;
      try {
        const one = (await get('/v1/admin/clients')).clients.find((c) => c.id === made.id);
        if (closed || !body.querySelector('[data-testid="device-code"]')) return;
        if (one?.state === 'active' && !one.code_until) {
          swap(body, note(`${made.name} is connected`, 'Its code is worth nothing now. If that was not your device, revoke the login under Settings, Access & agents.', 'good', 'check'), h('div', { class: 'actions' }, button('Add another', again)));
          return;
        }
        if (one?.state !== 'active' || now() > until) {
          swap(body, note('The code is over', 'Nobody used it, and its login has ended.', '', 'info'), h('div', { class: 'actions' }, button('Make another', again)));
          return;
        }
      } catch { /* It asks again. */ }
      timer = setTimeout(look, LOOK);
    };
    timer = setTimeout(look, LOOK);
  }

  const close = () => { closed = true; clearTimeout(timer); };
  if (phone) {
    swap(body, wayIn() ? form : [h('p', { class: 'soft' }, 'No phone reaches the station yet. Turn on an encrypted way in first, and come back.'), h('div', { class: 'actions' }, link('#/settings/phone', 'Turn on a way in', 'primary', 'link'))]);
    return { el: card({ is: 'act', 'data-testid': 'connect-phone' }, h('h2', {}, 'Connect a phone'), body,
      h('p', { class: 'dim small' }, 'To use this page on a phone without the app, ', h('a', { href: '#/settings/phone' }, 'sign it in'), '.')), close };
  }
  swap(body, form);
  return { el: h('details', { 'data-testid': 'add-device' }, h('summary', {}, 'Add a device'), body), close };
}
