// Is the station all right, and if not, what to do. History stays readable throughout.
import { h, icon, region, swap, ticking } from '../lib/dom.js';
import { fault } from '../lib/faults.js';
import { bytes, clock, span, when } from '../lib/format.js';
import { get, replace } from '../lib/api.js';
import { intention } from '../lib/scan.js';
import { activeDuties, can, mayScan, now, refresh, simulated, state, title, working } from '../lib/store.js';
import { alarm, block, badge, button, card, confirm, facts, link, note, page } from '../parts/fields.js';
import { swatch } from '../parts/timeline.js';

export async function render() {
  const kinds = { succeeded: simulated() ? 'simulation' : 'observed', failed: 'hardware_fault' };
  const duty = activeDuties()[0];
  let slots = [];
  const load = async () => { slots = duty ? (await get('/v1/jobs', { duty_id: duty.id, limit: 15 })).jobs.reverse() : []; };
  await load();
  const scan = intention();
  const check = h('div', { role: 'status' });

  function verify() {
    const recipe = duty?.profile_id || (state.profiles.find((p) => p.spectrum_sweep) || state.profiles[0])?.id;
    scan.run({ profile_id: recipe, start_within_seconds: 60 }, (step) => {
      const good = step.phase === 'succeeded';
      swap(check, good ? note('Fresh reading saved', 'The expected receiver answered with usable readings. Standing duties continue.', 'good', 'check') : h('p', { class: step.over || step.phase === 'refused' ? 'alarm' : 'soft' }, step.text));
      if (step.over) refresh().catch(() => {});
    });
  }

  async function accept(serial) {
    if (!await confirm('Use this HackRF from now on?', `The station will accept only the receiver with serial ${serial}. Readings from different receivers are not directly comparable.`, 'Accept this receiver', 'primary')) return;
    try { await replace('/v1/admin/receiver', { expected_serial: serial }); await refresh(); verify(); } catch (err) { swap(check, alarm(err.message)); }
  }

  const heading = region({}, () => [working(), state.station.receiver.reason, state.station.receiver.state], () => {
    const rx = state.station.receiver;
    return page(`${state.station.station_id} / station health`, rx.state === 'unknown' ? 'Receiver not used yet' : working() ? 'Receiver working' : fault(rx.reason).title, link('#/setup', 'Local setup', '', 'settings'));
  });

  const recover = region({ ...block('station', 'Receiver'), class: 'card', 'data-testid': 'recover' }, () => [state.station.receiver, state.latest?.id, state.station.hold, mayScan()], () => {
    const rx = state.station.receiver;
    const bad = !working();
    const f = fault(rx.reason);
    const may = mayScan() && !state.station.hold && state.profiles.length > 0;
    return [h('header', {}, h('h2', {}, bad ? 'Recover the receiver' : 'Receiver'), badge(bad ? 'warn' : rx.state === 'ok' ? 'good' : '', bad ? 'No current reading' : rx.state === 'ok' ? 'Verified' : 'Not used yet')), facts([
      ['Expected serial', h('span', { class: 'mono' }, rx.expected_serial || rx.hardware_serial || state.latest?.hardware_serial || 'Set by the first good reading')],
      rx.found_serial && ['Connected serial', h('span', { class: 'mono' }, rx.found_serial), 'warn'], ['Last good reading', state.latest ? when(state.latest.ended_at, true) : 'None yet'],
      state.latest && ['Reading age', ticking(() => span(now() - Date.parse(state.latest.ended_at))), bad ? 'warn' : ''],
    ]), h('hr'), bad && [h('div', { class: 'stack' }, h('div', {}, h('h3', {}, '1. Reconnect the original receiver'), h('p', { class: 'soft' }, f.fix), rx.detail && h('p', { class: 'dim small' }, `The station says: ${rx.detail}`)),
      h('div', {}, h('h3', {}, '2. Verify the receiver'), h('p', { class: 'soft' }, 'Takes one short reading and checks that it is the expected device.')), note('History stays intact', 'The gap stays marked after monitoring resumes. Nothing is filled in.')), h('hr')],
    h('div', { class: 'actions' }, button('Check receiver', verify, { tone: 'primary', mark: 'pulse', disabled: !may }), rx.found_serial && can('manage') && button('Accept the connected one', () => accept(rx.found_serial))),
    h('p', { class: 'dim small' }, !mayScan() ? 'This login cannot request scans, so it cannot check the receiver.' : 'This uses the receiver for one scan.')];
  });

  const sweeps = region({ ...block('measured'), class: 'card' }, () => [slots, working()], () => [h('header', {}, h('div', {}, h('h2', {}, duty ? title(duty.profile_id) : 'Standing duties'), h('p', { class: 'soft' }, duty ? slots.length === 1 ? `The latest scheduled sweep of duty ${duty.id}` : `The last ${slots.length} scheduled sweeps of duty ${duty.id}` : 'No standing duty is set.')), duty && !working() && badge('warn', 'Paused by the fault')),
    slots.length > 0 && [h('div', { class: 'sweeps' }, slots.map((j) => swatch(kinds[j.state] || 'idle'))),
      h('div', { class: 'under-chart mono dim' }, h('span', {}, clock(slots[0].started_at || slots[0].requested_at)), h('span', {}, clock(slots.at(-1).started_at || slots.at(-1).requested_at))),
      h('p', { class: 'soft' }, missed(slots))]]);

  const services = region({}, () => [state.station.journal.state, Math.round(state.station.journal.size_bytes / 1e5), activeDuties().length, working(), state.station.hold], () => {
    const j = state.station.journal;
    const row = (mark, name, text, tone, word) => h('li', {}, h('span', { class: 'mark' }, icon(mark)), h('div', {}, h('strong', {}, name), h('span', { class: 'soft' }, text)), badge(tone, word));
    return h('ul', { class: 'list' }, row('records', 'History and records', j.state === 'ok' ? `Saved evidence is readable. ${bytes(j.size_bytes)} in use.` : `The disk has a problem: ${j.detail}`, j.state === 'ok' ? 'good' : 'bad', j.state === 'ok' ? 'Writable' : 'Degraded'),
      row('history', 'Standing schedule', 'Duties are kept across faults and restarts. Missed sweeps are recorded as missed.', state.station.hold || !working() ? 'warn' : 'good', state.station.hold ? 'Held' : !activeDuties().length ? 'Empty' : working() ? 'Running' : 'Retrying'),
      row('chip', 'Receiver control', working() ? 'New observations can start.' : 'New observations are blocked until the receiver is back.', working() ? 'good' : 'warn', working() ? 'Available' : 'Blocked'));
  });
  let latest = `${state.latest?.id}${state.station.receiver.state}`;
  return {
    el: h('div', {}, heading, h('div', { class: 'split' }, h('div', { class: 'stack' }, sweeps, card({ is: 'station' }, h('header', {}, h('h2', {}, 'Local services'), badge('good', 'Station online')), services)), h('div', { class: 'stack' }, recover, check))),
    update() {
      [heading, recover, sweeps, services].forEach((r) => r.update());
      const next = `${state.latest?.id}${state.station.receiver.state}`;
      if (next === latest || state.silentSince) return;
      latest = next;
      load().then(() => sweeps.update()).catch(() => {});
    },
  };
}

function missed(slots) {
  const lost = slots.filter((j) => j.state === 'failed').length;
  return lost ? `${lost} of these gave no reading. Signals during that time are unknown.` : 'None of these failed.';
}
