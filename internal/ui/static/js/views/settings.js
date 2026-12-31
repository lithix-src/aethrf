// Settings of the station itself, and who may use it.
import { h, region, swap } from '../lib/dom.js';
import { bytes, span } from '../lib/format.js';
import { get, replace } from '../lib/api.js';
import { advanced, can, isOwner, refresh, simulated, state } from '../lib/store.js';
import { access } from '../parts/access.js';
import { limitsPage } from '../parts/limits.js';
import { loadModels, models } from '../parts/models.js';
import { myDevices } from '../parts/mydevices.js';
import { phone } from '../parts/phone.js';
import { radiosPage } from '../parts/radios.js';
import { remotes } from '../parts/remotes.js';
import { rootPage } from '../parts/rootpage.js';
import { voicePage } from '../parts/voicepage.js';
import { alarm, badge, card, confirm, facts, link, note, page, select, toggle } from '../parts/fields.js';

const day = 86400;
const terms = [7, 30, 90, 180, 365, 730].map((d) => [String(d * day), d === 365 ? '1 year' : d === 730 ? '2 years' : `${d} days`]);

const sizes = [100e6, 500e6, 1e9, 5e9, 10e9, 20e9].map((n) => [String(n), n >= 1e9 ? `${n / 1e9} GB` : bytes(n)]);

function tabs(now) {
  const places = [['settings', 'General'], ['settings/access', 'Access & agents'], ['settings/devices', 'Devices'], ['settings/models', 'Models'], ['settings/voice', 'Voice'], ['settings/limits', 'Limits'], ['settings/radios', 'Radios'], ['settings/remotes', 'My remotes'], ['settings/phone', 'Phone'], ['settings/root', 'Root'], ['setup', 'Local setup']];
  const el = h('div', { class: 'tabs', role: 'navigation', 'aria-label': 'Settings' }, places.map(([to, text]) => h('a', { href: `#/${to}`, 'aria-current': to === now && 'page' }, text)));
  // On a phone the row is wider than the screen.
  requestAnimationFrame(() => { const at = el.querySelector('[aria-current]'); if (at) el.scrollLeft = at.offsetLeft - el.offsetLeft - 60; });
  return el;
}

export { tabs };

function advancedCard() {
  const problem = h('div', {});
  const box = region({}, () => [advanced(), state.config.policy, can('manage')], () => {
    const on = advanced();
    return [toggle('Advanced RF controls', on, async (next) => {
      try { await replace('/v1/admin/ui-settings', { advanced_rf_controls: next }); await refresh(); swap(problem); } catch (err) { swap(problem, alarm(err.message)); }
    }, { disabled: !can('manage') }),
    h('p', { class: 'soft' }, 'For people who know radio hardware. Adds a “Tune” button to the Station screen, for one-off scans with your own settings. Standing duties never change.'),
    facts([['Manual settings by other logins', state.config.policy.allow_manual_overrides ? 'Allowed by the station' : 'Refused by the station']]),
    h('p', { class: 'dim small' }, 'This switch shows and hides controls. What other logins may do is decided on the station, by policy.allow_manual_overrides in its configuration file. The owner may always.')];
  });
  return { el: card({ is: 'set' }, h('header', {}, h('h2', {}, 'RF engineer mode')), box, problem), update: () => box.update() };
}

function retentionCard(keep) {
  const problem = h('div', {});
  let current = keep;
  async function change(key, next) {
    if (next < current[key] && !await confirm('Keep less data?', 'Older data is deleted at the next cleanup. This cannot be undone.', 'Delete older data')) { swap(form, fields()); return; }
    try { current = await replace('/v1/admin/retention', { ...current, [key]: next }); swap(problem); } catch (err) { swap(problem, alarm(err.message)); }
    swap(form, fields());
  }
  const field = (key, label) => {
    const value = String(current[key]);
    const options = terms.some(([v]) => v === value) ? terms : [[value, span(current[key] * 1000)], ...terms];
    return select(label, options, value, (next) => change(key, Number(next)), { disabled: !isOwner() });
  };
  const size = (key, label) => {
    const value = String(current[key]);
    const options = sizes.some(([v]) => v === value) ? sizes : [[value, bytes(current[key])], ...sizes];
    return select(label, options, value, (next) => change(key, Number(next)), { disabled: !isOwner() });
  };
  const fields = () => [field('spectra_seconds', 'Full spectra'), field('observations_seconds', 'Observations and coverage'), field('events_seconds', 'Event log'), current.audio_seconds && field('audio_seconds', 'Recorded sound'), current.audio_max_bytes && size('audio_max_bytes', 'Space for recorded sound'), current.video_seconds && field('video_seconds', 'Recorded television'), current.video_max_bytes && size('video_max_bytes', 'Space for recorded television'), current.discussions_seconds && field('discussions_seconds', 'Questions to a model')];
  const form = h('div', { class: 'stack' }, fields());
  return card({ is: 'set', 'data-testid': 'retention' }, h('h2', {}, 'How long data is kept'), h('p', { class: 'soft' }, 'Removed time shows as “Nothing known”, never as quiet.'), form,
    !isOwner() && h('p', { class: 'dim small' }, 'Only the owner can change this.'), problem);
}

const parts = { access: 'Access & agents', devices: 'Devices', models: 'Models', voice: 'Voice', limits: 'Limits', radios: 'Radios', remotes: 'My remotes', phone: 'Use it on a phone', root: 'Root' };

export async function render({ rest, query }) {
  const part = parts[rest[0]] ? `settings/${rest[0]}` : 'settings';
  const head = page(`Settings / ${state.station.station_id}`, parts[rest[0]] || 'Settings', isOwner() && badge('good', 'Signed in as owner'));
  if (rest[0] === 'remotes') {
    const view = await remotes(Number(query.get('hz')));
    return { el: h('div', {}, head, tabs(part), view.el), close: view.close };
  }
  if (rest[0] === 'radios') {
    const view = await radiosPage();
    return { el: h('div', {}, head, tabs(part), view.el), update: view.update };
  }
  if (rest[0] === 'voice') {
    const view = voicePage();
    return { el: h('div', {}, head, tabs(part), view.el), close: view.close };
  }
  if (rest[0] === 'root') {
    const view = await rootPage();
    return { el: h('div', {}, head, tabs(part), view.el), close: view.close };
  }
  if (rest[0] === 'limits') return { el: h('div', {}, head, tabs(part), await limitsPage()) };
  if (!can('audit') || !state.config) {
    return { el: h('div', {}, head, tabs(part), note('This login cannot see settings', 'Ask the owner for a login with the level “manage”.', '', 'lock')) };
  }
  if (rest[0] === 'devices') {
    const view = await myDevices();
    return { el: h('div', {}, head, tabs(part), view.el), update: view.update, close: view.close };
  }
  if (rest[0] === 'phone') return { el: h('div', {}, head, tabs(part), phone()) };
  if (rest[0] === 'models') {
    const view = await models();
    return { el: h('div', {}, head, tabs(part), view.el), close: view.close };
  }
  if (rest[0] === 'access') {
    const view = access(await loadModels());
    return { el: h('div', {}, head, tabs(part), view.el), update: view.update };
  }
  const [keep, defaults] = await Promise.all([get('/v1/admin/retention'), get('/v1/admin/hardware-defaults')]);
  const rf = advancedCard();
  const c = state.config;
  return {
    el: h('div', {}, head, tabs(part), h('div', { class: 'split' }, h('div', { class: 'stack' }, rf.el, retentionCard(keep)),
      h('div', { class: 'stack' }, card({ is: 'station' }, h('h2', {}, 'This station'), h('hr'), facts([
        ['Name', c.station_id], ['Version', state.station.version], ['Radios', h('a', { href: '#/settings/radios' }, state.radios.length === 1 ? simulated() ? 'Simulated' : 'HackRF One' : String(state.radios.length))], ['Direction', 'Receive only'],
        ['Network', c.network.open ? c.network.listen : 'Closed'], ['Encryption', c.network.tls ? 'TLS' : 'None: use it on this computer only', c.network.tls ? '' : 'warn'],
        c.live && ['A live view ends', `after ${span(c.live.max_session_seconds * 1000)}, or ${span(c.live.unattended_seconds * 1000)} after its page is closed`],
        ['Gain for new recipes', `LNA ${defaults.lna_gain_db} dB, VGA ${defaults.vga_gain_db} dB`],
      ]), h('hr'), h('p', { class: 'dim small' }, 'Name, network and policy are set in the configuration file. ', h('a', { href: '#/settings/limits' }, 'Change the limits'))),
      card({ is: 'set' }, h('h2', {}, 'Agents'), h('p', { class: 'soft' }, 'The station works alone. Give agent systems and programs a login if you want to.'), h('hr'), link('#/agents', 'Connect an agent', 'wide', 'agent'))))),
    update: () => rf.update(),
  };
}
