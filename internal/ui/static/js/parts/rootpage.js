// “Root”: how an owner proves over the network that they hold their login, which keys there are, and who has unlocked it.
import { h, swap } from '../lib/dom.js';
import { when } from '../lib/format.js';
import { get, post, remove } from '../lib/api.js';
import { addPasskey, forgetRoot, hasPasskeys, rootState, whenRootChanges } from '../lib/root.js';
import { can, state } from '../lib/store.js';
import { drawn } from './adddevice.js';
import { alarm, ask, badge, button, card, confirm, copy, facts, note, select, table } from './fields.js';
import { askForRoot } from './root.js';

const path = '/v1/admin/root';
const run = (command) => h('div', { class: 'inline command' }, h('code', {}, command), copy(() => command));
const ways = { passkey: 'Browser', device_key: 'App', code: 'Code' };
const mine = (o) => o.client_id === state.me.client_id;

export async function rootPage() {
  const body = h('div', { class: 'split', 'data-testid': 'root-page' });
  const problem = h('div', {});
  let shown = null; // Codes that were just made. They are nowhere else.
  const did = (f) => async () => { swap(problem); try { await f(); await draw(); } catch (err) { swap(problem, alarm(err.message)); } };

  const add = (how) => hasPasskeys() && how.passkeys_here
    ? button('Add this browser', did(() => ask('Add this browser', 'What do you call this device?', 'Go on', async (name) => { await addPasskey(name); await draw(); })), { tone: 'primary', mark: 'lock' })
    : h('p', { class: 'small soft' }, 'A browser can use a fingerprint only at an encrypted address with a name, such as that of Tailscale. Here, use codes.');
  const makeCodes = (left) => did(async () => {
    if (left && !await confirm('Make new recovery codes?', 'The older ones stop working at once.', 'Make new codes')) return;
    shown = (await post(`${path}/recovery-codes`, { replace: true })).codes;
  });
  const codesCard = (all) => card({ is: 'set', 'data-testid': 'root-codes' }, h('h2', {}, 'Recovery codes'),
    shown ? [note('Write these down now', 'They are shown only once. Keep them where you find them without this device. Each works once.', 'warn', 'info'), h('div', { class: 'secret' }, shown.join('\n')), h('div', { class: 'actions' }, copy(() => shown.join('\n')), button('I have them', () => { shown = null; draw(); }, { tone: 'primary' }))]
      : [h('p', { class: 'soft' }, all.codes_left ? `${all.codes_left} of 10 still work. They let you in without your device.` : 'They let you in when you lose your device. Root cannot be turned on without them.'), h('div', { class: 'actions' }, button(all.codes_left ? 'Make new codes' : 'Make recovery codes', makeCodes(all.codes_left), { tone: all.codes_left ? '' : 'primary' }))]);

  async function another() {
    const made = await post(`${path}/setup-code`, { lasts: 'usual' });
    const picture = h('div', { class: 'stack' });
    const pick = (i) => { const one = made.links[Number(i)]; swap(picture, drawn(one.qr), h('details', {}, h('summary', {}, 'As text'), h('div', { class: 'secret' }, one.url), copy(() => one.url))); };
    if (made.links.length) pick(0);
    const box = h('dialog', { 'aria-label': 'One more device', onclose: () => box.remove() }, h('h2', {}, 'One more device'),
      h('p', {}, 'Sign the device in first. Then open this link in its browser. It unlocks root there once, within 15 minutes, and that device can add itself.'),
      made.links.length > 1 && select('It reaches the station at', made.links.map((one, i) => [String(i), new URL(one.url).host]), '0', pick),
      made.links.length ? picture : h('div', { class: 'secret' }, made.code), h('div', { class: 'actions' }, button('Close', () => box.close())));
    document.body.append(box);
    box.showModal();
  }

  const keysCard = (all, how) => card({ is: 'set', 'data-testid': 'root-keys' }, h('h2', {}, 'Devices that can unlock it'),
    all.keys.length ? table(['Device', 'Login', 'Kind', 'Added', ''], all.keys.map((k) => h('tr', {}, h('td', {}, k.name, mine(k) && ' ', mine(k) && badge('', 'This login')), h('td', {}, k.client_name), h('td', {}, ways[k.kind], k.address && h('div', { class: 'dim small' }, k.address)), h('td', {}, when(k.added_at)),
      h('td', {}, button('Remove', did(async () => { if (await confirm(`Remove ${k.name}?`, 'It cannot unlock root any more. Its login stays.', 'Remove')) { await remove(`${path}/keys/${k.id}`); if (mine(k)) forgetRoot(); } }), { tone: 'quiet' })))))
      : h('p', { class: 'soft' }, 'None yet. Without one you need a code each time.'),
    how.unlocked && h('div', { class: 'actions' }, add(how), button('One more device', did(another))));

  const sessions = (all) => card({ is: 'station', 'data-testid': 'root-sessions' }, h('h2', {}, 'Unlocked now'),
    all.sessions.length ? table(['Login', 'With', 'Since', 'Until', ''], all.sessions.map((o) => h('tr', {}, h('td', {}, o.client_name, mine(o) && ' ', mine(o) && badge('', 'This login')), h('td', {}, ways[o.way]), h('td', {}, when(o.since)), h('td', {}, when(o.until)),
      h('td', {}, button('End', did(async () => { await remove(`${path}/sessions/${o.id}`); if (mine(o)) forgetRoot(); }), { tone: 'quiet' })))))
      : h('p', { class: 'soft' }, 'Nobody over the network. The station’s own computer always is.'));

  const about = (on) => card({ is: 'know' }, h('h2', {}, 'What root is'), h('p', { class: 'soft' }, 'Somebody who copies your login, or finds your phone unlocked, should not be able to take over the station. With root on, a login alone does everyday work: watch, scan, ask, and change the schedule. Logins, the agent’s access, tools, limits, deleting and releasing the emergency stop wait for your fingerprint.'),
    facts([['It holds for', '15 minutes'], ['The emergency stop', 'Never needs it'], ['Agents', 'Never have it']]), on && h('p', { class: 'dim small' }, 'If everything is lost, run task root:reset on the station’s computer.'));

  async function draw() {
    const how = await rootState();
    const all = can('audit') ? await get(path) : null;
    const begin = card({ is: 'act', 'data-testid': 'root-begin' }, h('header', {}, h('h2', {}, how.on ? 'Root is on' : 'Root is off'), badge(how.on ? 'good' : '', how.on ? (how.unlocked ? 'Unlocked here' : 'Locked') : 'Off')),
      !how.on && !how.unlocked && [h('p', { class: 'soft' }, 'Every owner’s login has all rights now, wherever it is used. Setting this up begins on the station’s computer, so that nobody with a copied login can. Run this there, and open its link in this browser:'), run('task root:setup'), h('p', { class: 'small' }, 'For a phone:'), run('task root:phone')],
      !how.on && how.unlocked && [h('p', { class: 'soft' }, 'First add this device and make recovery codes. Then turn it on.'), h('div', { class: 'actions' }, button('Turn root on', did(async () => { await post(path); }), { tone: 'primary', disabled: !all?.codes_left || Boolean(shown) }))],
      how.on && !how.unlocked && [h('p', { class: 'soft' }, 'This login does everyday work until you unlock it.'), h('div', { class: 'actions' }, button('Unlock root', did(askForRoot), { tone: 'primary', mark: 'lock' }))],
      how.on && how.unlocked && h('div', { class: 'actions' }, button('Turn root off', did(async () => { if (await confirm('Turn root off?', 'Every owner’s login then has all rights again, and every key and code is forgotten.', 'Turn it off')) { await remove(path); forgetRoot(); } }), { tone: 'quiet' })));
    const more = all && (how.on || how.unlocked);
    swap(body, h('div', { class: 'stack' }, begin, problem, more && keysCard(all, how), more && how.unlocked && codesCard(all), more && sessions(all)), h('div', { class: 'stack' }, about(how.on)));
  }

  await draw();
  const off = whenRootChanges(() => draw().catch(() => {}));
  return { el: body, close: off };
}
