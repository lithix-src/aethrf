// The bar under the menu, on every screen: who has the receiver, and the owner's stop.
import { h, region, ticking } from '../lib/dom.js';
import { fault } from '../lib/faults.js';
import { countdown, span, when } from '../lib/format.js';
import { post, remove } from '../lib/api.js';
import { finish, mayFinish } from '../lib/live.js';
import { grantOf, who } from '../lib/people.js';
import { broken, several } from '../lib/radios.js';
import { us } from '../lib/us.js';
import { part } from '../lib/mesh.js';
import { allRunning, isOwner, nextDuty, now, profile, refresh, state, title, waiting } from '../lib/store.js';
import { alarm, button, confirm } from './fields.js';
import { mayStop, stopJob, stopStatus } from './stop.js';

const most = (job) => (job.live ? state.config?.live?.max_session_seconds : profile(job.profile_id)?.max_duration_seconds);
export const elapsed = (job) => ticking(() => `${span(now() - Date.parse(job.started_at))}${most(job) ? ` of ${span(most(job) * 1000)} at most` : ''}`);

function headline() {
  const jobs = allRunning();
  // One radio can receive several broadcasts at once.
  const alongside = (r, j) => r.receiving?.jobs.some((one) => one.job_id === j.id);
  const lead = jobs.filter((j) => state.radios.some((r) => r.active_job_id === j.id) || !state.radios.some((r) => alongside(r, j)));
  const together = (j) => jobs.filter((one) => state.radios.some((r) => r.active_job_id === j.id && alongside(r, one))).length;
  const does = (j) => (together(j) > 1 ? `${together(j)} broadcasts` : title(j.profile_id));
  if (jobs.length > 1) return [h('span', { class: 'dot busy' }), h('strong', {}, lead.length > 1 ? `${lead.length} receivers at work` : 'Receiver at work'), lead.map((j) => h('span', {}, `${state.radios.find((r) => r.active_job_id === j.id)?.name || 'Another'}: ${does(j)}`))];
  const [job] = jobs;
  if (job) {
    const w = who(job);
    const grant = grantOf(job);
    return [h('span', { class: `dot busy ${w.kind}` }), h('strong', {}, w.name), h('span', {}, w.detail), job.live ? h('a', { href: '#/live' }, `Live: ${title(job.profile_id)}`) : h('span', {}, title(job.profile_id)), h('span', { class: 'mono' }, elapsed(job)),
      grant && h('span', { class: 'mono' }, 'access ends in ', ticking(() => countdown(Date.parse(grant.expires_at) - now())))];
  }
  const [bad] = broken();
  if (bad) {
    const f = fault(bad.reason, bad.kind);
    return [h('span', { class: 'dot fault' }), h('strong', {}, several() ? `${bad.name}: ${f.title}` : f.title), h('span', {}, 'since ', when(bad.since)), h('a', { href: bad.id === 'main' ? '#/health' : '#/settings/radios' }, 'How to fix it')];
  }
  const duty = nextDuty();
  return [h('span', { class: 'dot' }), h('strong', {}, 'Receiver free'), duty
    ? h('span', {}, `Next: ${title(duty.profile_id)}, standing duty, in `, ticking(() => countdown(Date.parse(duty.next_due_at) - now())))
    : h('span', {}, 'No standing duty is scheduled')];
}

const problem = h('div', { class: 'strip-problem' });
const act = (f) => async () => {
  problem.replaceChildren();
  try { await f(); await refresh(); } catch (err) { problem.replaceChildren(alarm(err.message)); }
};

// stopper ends a scan, which discards it, or a live session, which keeps it.
export function stopper(job) {
  if (job.live && mayFinish(job)) return button(job.state === 'stopping' ? 'Stopping' : 'Stop live', act(() => finish(job)), { tone: 'danger', mark: 'stop', disabled: job.state === 'stopping' });
  return mayStop(job) && button(job.state === 'stopping' ? 'Stopping' : 'Stop observation', () => stopJob(job), { tone: 'danger', mark: 'stop', disabled: job.state === 'stopping' });
}

const hold = act(async () => {
  const yes = await confirm('Emergency stop', 'This stops the receiver now and holds every standing duty and every waiting scan, also after a restart, until you release it.', 'Hold the receiver');
  if (yes) await post('/v1/admin/emergency-stop');
});

export function strip() {
  const bar = region({ class: 'strip', 'data-testid': 'authority' }, () => {
    return [allRunning(), waiting().length, state.radios.map((r) => [r.name, r.state, r.reason, r.active_job_id, r.receiving?.jobs.length]), state.station.hold, nextDuty(), state.profiles.length, state.grants.length, us.following, part.on];
  }, () => {
    const [job, more] = allRunning();
    const queued = waiting().length;
    return [h('div', { class: 'owner-now' }, headline()), h('div', { class: 'strip-actions' },
      us.following && h('a', { href: '#/map?panel=us', 'data-testid': 'following' }, 'Sharing where we are'),
      part.on && h('a', { href: '#/map?panel=sources', 'data-testid': 'takes-part' }, 'This device takes part'),
      h('a', { href: '#/queue', class: queued ? 'mono' : 'mono none' }, queued ? `${queued} waiting` : 'Nothing waiting'),
      more ? h('a', { class: 'button', href: '#/queue' }, 'Stop one of them') : job && stopper(job),
      isOwner() && !state.station.hold && button('Emergency stop', hold, { tone: 'quiet-danger' }))];
  });
  const held = region({}, () => state.station.hold, () => state.station.hold && h('div', { class: 'strip-note held', 'data-testid': 'hold' },
    h('p', {}, h('strong', {}, 'Emergency stop. '), `The receiver is held since ${when(state.station.hold.since, true)}. No duty and no scan will start.`),
    isOwner() && button('Release', act(() => remove('/v1/admin/emergency-stop')), { tone: 'primary' })));
  const status = stopStatus();
  const el = h('div', { class: 'strip-box' }, bar, held, status, problem);
  el.update = () => [bar, held, status].forEach((part) => part.update());
  // On the first page it stays in sight, and what stays below it has to know its height.
  new ResizeObserver(() => document.documentElement.style.setProperty('--strip', `${Math.ceil(el.offsetHeight)}px`)).observe(el);
  return el;
}
