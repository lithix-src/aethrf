// The first look at a new station: is it ready to watch by itself?
import { h, icon, region } from '../lib/dom.js';
import { fault } from '../lib/faults.js';
import { every, extent, plural, when } from '../lib/format.js';
import { ENOUGH, spectraOf } from '../lib/spectra.js';
import { activeDuties, isOwner, profile, simulated, state, title, working } from '../lib/store.js';
import { badge, block, card, facts, link, note, page } from '../parts/fields.js';
import { loadModels, stateOf } from '../parts/models.js';
import { tabs } from './settings.js';

export async function render() {
  const duty = activeDuties()[0];
  const stored = duty ? (await spectraOf(duty.profile_id, { most: ENOUGH })).length : 0;
  const recipe = profile(duty?.profile_id);

  const receiver = region({ ...block('station'), class: 'card' }, () => [state.station.receiver, state.latest?.id], () => {
    const rx = state.station.receiver;
    const good = rx.state === 'ok';
    const serial = rx.expected_serial || rx.hardware_serial || state.latest?.hardware_serial;
    return [h('header', {}, h('h2', {}, 'Receiver'), badge(good ? 'good' : working() ? '' : 'warn', good ? 'Verified' : working() ? 'Not checked yet' : fault(rx.reason).title)),
      h('p', { class: 'soft' }, 'The station remembers the first HackRF that works. It uses another one only after you add it. ', h('a', { href: '#/settings/radios' }, 'Add more radios')), h('hr'), facts([
        ['Device', simulated() ? 'Simulated receiver' : 'HackRF One'], ['Bound to serial', serial ? h('span', { class: 'mono' }, serial) : 'Not bound yet'], ['Test reading', state.latest ? `Saved ${when(state.latest.ended_at, true)}` : 'None yet'],
      ]), h('hr'), link('#/health', working() ? 'Check the receiver' : 'Fix the receiver', working() ? '' : 'primary', 'pulse')];
  });

  const ready = region({ ...block('station', 'Is it ready?'), class: 'card' }, () => [state.station.receiver.state, state.station.journal.state, stored, state.latest?.id], () => {
    const item = (good, name, text) => h('li', {}, h('span', { class: `mark ${good ? 'good' : 'warn'}` }, icon(good ? 'check' : 'warn')), h('div', {}, h('strong', {}, name), h('span', { class: 'soft' }, text)));
    const rx = state.station.receiver;
    const disk = state.station.journal.state === 'ok';
    const all = rx.state === 'ok' && disk && duty;
    return [h('h2', {}, all ? 'Ready to monitor' : 'Before it can monitor'), h('ul', { class: 'list' }, item(isOwner(), 'Owner access', isOwner() ? 'You manage this station without any cloud account.' : 'You are signed in with a limited login.'),
      item(rx.state === 'ok', rx.state === 'ok' ? 'Receiver check passed' : 'Receiver not verified', rx.state === 'ok' ? 'The last sweep gave usable readings.' : working() ? 'The first sweep will tell.' : fault(rx.reason).fix),
      item(disk, disk ? 'Local storage writable' : 'Local storage has a problem', disk ? 'History and records are saved on this computer.' : state.station.journal.detail)),
    h('hr'), stored < ENOUGH ? note('Building a baseline', `Single sweeps are visible at once. Typical levels appear after ${ENOUGH} comparable readings. There are ${plural(stored, 'reading')} so far.`)
      : note('Baseline ready', 'There are enough readings to say what is typical.', 'good', 'check'), h('hr'), link('#/station', 'Open the station monitor', 'primary wide', 'arrow')];
  });

  const net = state.config?.network;
  const connected = net ? await loadModels() : [];
  return {
    el: h('div', {}, page('Settings / local setup', 'Set up this station', isOwner() && badge('good', 'Local owner')), tabs('setup'), h('div', { class: 'split' }, h('div', { class: 'stack' }, receiver,
      card({ is: ['set', 'Schedule'] }, h('h2', {}, 'Standing duty'), h('p', { class: 'soft' }, 'The station runs this by itself, also when no browser is open and after a restart.'), h('hr'), duty ? facts([
        ['Station name', state.station.station_id], ['Recipe', title(duty.profile_id)], recipe && ['Range', extent(recipe)], ['Sweeps', every(duty.cadence_seconds)], activeDuties().length > 1 && ['Other duties', plural(activeDuties().length - 1, 'more duty').replace('dutys', 'duties')], ['After a restart', 'Resumes by itself'],
      ]) : h('p', {}, 'None is set, so the station observes only on request.'), h('hr'), link('#/recipes', 'Change recipes and schedules', '', 'recipes')),
      net && card({ is: 'set' }, h('header', {}, h('h2', {}, 'External access'), badge('', 'Optional')), facts([
        ['This page answers on', net.open ? net.listen : 'the local socket only'], ['Models of your own', connected.length ? connected.map((c) => `${c.name}: ${stateOf(c)[1].toLowerCase()}`).join(', ') : 'None, and none is needed'], ['Cloud account', 'None needed'],
      ]), h('hr'), link('#/settings/access', 'Logins for other programs', '', 'link'))), h('div', { class: 'stack' }, ready))),
    update: () => { receiver.update(); ready.update(); },
  };
}
