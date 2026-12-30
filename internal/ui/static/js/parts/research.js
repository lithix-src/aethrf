// "Searching the internet": where the local agent may look up what a signal is. Everything
// is off until an owner turns it on, and this card connects to nothing.
import { h, region, swap } from '../lib/dom.js';
import { get, replace } from '../lib/api.js';
import { isOwner } from '../lib/store.js';
import { alarm, badge, card, toggle } from './fields.js';

const path = '/v1/admin/research';
export const loadResearch = () => get(path).then((r) => r.services);

const about = (s) => {
  if (s.needs_token && !s.has_token) return 'Needs a token of your own. Set AETHERRF_BRAVE_TOKEN where the station starts, and restart it. Until then it stays off.';
  if (s.needs_token) return 'The whole internet, with your token, which is never shown. What it finds is not kept with a discussion, because its terms do not allow that.';
  return 'The English encyclopedia. It needs no token.';
};

export function research(services) {
  const problem = h('div', {});
  const isOn = () => services.some((s) => s.on);
  const mark = region({}, isOn, () => badge(isOn() ? 'data' : '', isOn() ? 'On' : 'Off'));
  const box = region({ class: 'stack' }, () => [services], () => [
    h('p', { class: 'soft' }, 'The local agent can look up what a kind of signal is. What it searches for leaves your computer.'),
    services.map((s) => h('div', {}, toggle(s.title, s.on, (next) => change(s.id, next), { disabled: !isOwner() || (s.needs_token && !s.has_token) }), h('p', { class: 'dim small' }, about(s)))),
    h('p', { class: 'dim small' }, 'Only a few words are sent, and each answer lists them. Positions, serial numbers, codes of remotes and whole records are never sent. After a search the agent cannot start a scan in that discussion, only propose one.'),
    h('p', { class: 'dim small' }, 'The ', h('a', { href: 'https://www.sigidwiki.com', target: '_blank', rel: 'noopener noreferrer' }, 'Signal Identification Wiki'), ' is good at naming signals. It does not say that programs may read it, so the agent does not, and this link is for you.'),
    !isOwner() && h('p', { class: 'dim small' }, 'Only an owner can change this.')]);

  async function change(id, next) {
    const on = services.filter((s) => (s.id === id ? next : s.on)).map((s) => s.id);
    try { services = (await replace(path, { services: on })).services; swap(problem); } catch (err) { swap(problem, alarm(err.message)); }
    mark.update();
    box.update();
  }
  return card({ is: 'set', 'data-testid': 'research' }, h('details', {}, h('summary', {}, h('h2', {}, 'Searching the internet'), mark), h('div', { class: 'stack' }, box, problem)));
}
