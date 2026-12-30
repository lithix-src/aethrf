// Who has the receiver, who is next, and what ran lately.
import { h, region, ticking } from '../lib/dom.js';
import { fault, why } from '../lib/faults.js';
import { clock, countdown, extent, plural, span, when } from '../lib/format.js';
import { get, post } from '../lib/api.js';
import { grantOf, who } from '../lib/people.js';
import { broken, radioName, several } from '../lib/radios.js';
import { activeDuties, allRunning, mayScan, now, profile, refresh, state, title, waiting } from '../lib/store.js';
import { alarm, block, badge, button, card, link, note, page, table } from '../parts/fields.js';
import { mayStop } from '../parts/stop.js';
import { elapsed, stopper } from '../parts/strip.js';

const words = { succeeded: ['good', 'Saved'], failed: ['warn', 'No reading'], cancelled: ['', 'Stopped'], expired: ['', 'Too late'], interrupted: ['warn', 'Interrupted'], declined: ['', 'Declined'], running: ['data', 'Running'], stopping: ['warn', 'Stopping'], queued: ['', 'Waiting'] };
export const outcome = (job) => badge(...(words[job.state] || ['', job.state]));

function current() {
  const jobs = allRunning();
  if (!jobs.length) {
    if (state.station.hold) return [h('header', {}, h('h2', {}, 'Held by the owner'), badge('bad', 'Emergency stop')), h('p', { class: 'soft' }, 'Nothing starts until the owner releases the receiver.')];
    const [bad] = broken();
    if (bad) return [h('header', {}, h('h2', {}, `${several() ? `${bad.name}: ` : ''}${fault(bad.reason).title}`), badge('warn', 'No reading')), h('p', { class: 'soft' }, 'Each duty tries again at its next slot. ', h('a', { href: '#/health' }, 'How to fix it'))];
    return [h('header', {}, h('h2', {}, 'The receiver is free'), badge('good', 'Ready')), h('p', { class: 'soft' }, 'Nothing is running. The next scheduled sweep starts by itself.')];
  }
  return jobs.flatMap((job, i) => [i > 0 && h('hr'), ...one(job)]);
}

function one(job) {
  const on = state.radios.find((r) => r.active_job_id === job.id);
  const w = who(job);
  const p = profile(job.profile_id);
  const grant = grantOf(job);
  const progress = on?.progress;
  const done = progress ? progress.sweeps_done / progress.sweeps_total : 0;
  return [h('header', {}, h('div', { class: 'actions' }, outcome(job), several() && on && badge('', on.name)), h('span', { class: 'mono dim' }, `Started ${clock(job.started_at, true)}`)),
    h('div', { class: 'setting' }, h('div', {}, h('h2', { class: 'big' }, title(job.profile_id)), h('p', { class: 'soft' }, job.tune ? `${job.tune.frequency_hz / 1e6} MHz · ` : p ? `${extent(p)} · ` : '', h('strong', {}, w.name), ` · ${w.detail}`)),
      h('div', { class: 'actions' }, job.live && link(`#/live?job=${job.id}`, 'Open live view', '', 'live'), stopper(job))),
    !job.live && h('div', { class: 'progress', role: 'progressbar', 'aria-label': 'Sweeps done', 'aria-valuenow': Math.round(done * 100), 'aria-valuemin': 0, 'aria-valuemax': 100, vars: { '--done': `${done * 100}%` } }, h('span', {})),
    h('div', { class: 'under-chart soft' }, h('span', {}, progress ? `${progress.sweeps_done} of ${plural(progress.sweeps_total, 'sweep')} done` : job.live ? 'Live, until someone stops it' : 'Measuring'), h('span', { class: 'mono' }, elapsed(job))),
    grant && h('p', { class: 'soft' }, `This grant allows ${plural(grant.max_jobs, 'scan')}, ${grant.jobs_used} used. Access ends in `, ticking(() => countdown(Date.parse(grant.expires_at) - now())), '.'),
    h('p', { class: 'dim small' }, job.live ? 'Stopping keeps what the live view measured. Standing duties that came due run next.' : 'Stopping ends the scan at a safe boundary and discards its partial reading. Standing duties stay.')];
}

function next(problem) {
  const rows = [
    ...waiting().map((j) => ({ at: j.requested_at, job: j, by: who(j) })),
    ...activeDuties().map((d) => ({ at: d.next_due_at, duty: d, by: { name: 'Standing duty', detail: d.id } })),
  ].sort((a, b) => a.at.localeCompare(b.at));
  if (!rows.length) return h('p', { class: 'soft' }, 'Nothing is scheduled. Give a recipe a schedule under Recipes.');
  const drop = (job) => async () => { try { await post(`/v1/jobs/${job.id}/cancel`); await refresh(); } catch (err) { problem.replaceChildren(alarm(err.message)); } };
  return table(['Start', 'Recipe', 'Requested by', ''], rows.map(({ job, duty, by, at }) => h('tr', {}, h('td', { class: 'mono' }, job ? 'When free' : when(at, true)), h('td', {}, h('strong', {}, title((job || duty).profile_id)), job?.live && badge('data', 'Live'), several() && (job || duty).receiver_id && badge('', radioName((job || duty).receiver_id))), h('td', { class: 'soft' }, `${by.name} · ${by.detail}`),
      h('td', {}, job ? mayStop(job) && button('Remove', drop(job)) : badge('data', state.station.hold ? 'Held' : 'Scheduled')))));
}

export async function render() {
  let recent = [];
  const load = async () => { recent = (await get('/v1/jobs', { limit: 25 })).jobs.filter((j) => !['queued', 'running', 'stopping'].includes(j.state)); };
  await load();
  const problem = h('div', {});
  const nowCard = region({ ...block('station', 'Now'), class: 'card', 'data-testid': 'now' }, () => [allRunning(), state.radios, state.station.hold, state.grants.length, state.clients.length], current);
  const upNext = region({}, () => [waiting(), activeDuties(), state.station.hold, state.clients.length], () => next(problem));
  const log = region({}, () => [recent, state.profiles.length, state.clients.length], () => (recent.length ? h('ul', { class: 'log' }, recent.map((j) => {
    const w = who(j);
    return h('li', {}, h('span', { class: 'mono dim' }, clock(j.ended_at || j.requested_at, true)), h('div', {}, h('div', { class: 'setting' }, h('strong', {}, j.observation_id ? h('a', { href: `#/record/${j.observation_id}` }, title(j.profile_id)) : title(j.profile_id)), outcome(j)),
      h('span', { class: 'soft small' }, `${w.name} · ${w.detail}`), j.reason && h('p', { class: 'dim small' }, why(j.reason)), j.started_at && j.ended_at && h('p', { class: 'dim small' }, `took ${span(Date.parse(j.ended_at) - Date.parse(j.started_at))}`)));
  })) : h('p', { class: 'soft' }, 'Nothing has run yet.')));
  const ids = () => allRunning().map((j) => j.id).join();
  let last = ids();
  let latest = state.latest?.id;
  return {
    el: h('div', {}, page(`Queue / ${several() ? plural(state.radios.length, 'receiver') : 'one receiver'}`, 'Receiver activity', link('#/plan', 'New observation', mayScan() ? 'primary' : '', 'plus')),
      h('div', { class: 'split' }, h('div', { class: 'stack' }, nowCard, card({ is: ['station', 'Waiting'] }, h('header', {}, h('h2', {}, 'Up next'), badge('', plural(state.radios.length, 'receiver'))), upNext, problem,
        h('p', { class: 'dim small' }, `${several() ? 'Each radio does one observation at a time.' : 'One observation runs at a time.'} Whoever has waited longest goes next, and nothing is interrupted to make room.`))),
      card({ is: ['station', 'What happened'] }, h('header', {}, h('h2', {}, 'Observation log')), log, h('hr'), note('Stop at the next safe point', '“Stop requested” becomes “Stopped” only when the station confirms it.')))),
    update() {
      nowCard.update();
      upNext.update();
      log.update();
      if (state.silentSince || last === ids() && latest === state.latest?.id) return;
      [last, latest] = [ids(), state.latest?.id];
      load().then(() => log.update()).catch(() => { last = null; });
    },
  };
}
