// One frequency over time, the hours nobody watched, and what stands out.
import { canAsk } from '../parts/ask.js';
import { h, icon, swap } from '../lib/dom.js';
import { gap } from '../lib/faults.js';
import { change, clock, db, megahertz, plural, span, when, zone } from '../lib/format.js';
import { get } from '../lib/api.js';
import { bandAt } from '../lib/bands.js';
import { company, follow, jumps, outages } from '../lib/change.js';
import { comparable, ENOUGH, levelAt, notable, spectraOf, strongest, usual } from '../lib/spectra.js';
import { activeDuties, now, profile, state, title } from '../lib/store.js';
import { changesOf } from '../parts/changes.js';
import { alarm, button, card, choice, facts, link, note, page, select } from '../parts/fields.js';
import { blind, parse, ribbon, states } from '../parts/timeline.js';
import { trend } from '../parts/trend.js';
import { kindOf, several, shownRadio } from '../lib/radios.js';

const hour = 3600_000;
const spans = { '1h': hour, '6h': 6 * hour, '24h': 24 * hour, '7d': 7 * 24 * hour };
const sweeps = () => state.profiles.filter((p) => p.spectrum_sweep);
const MOST = 2100; // A week at the usual 5 minutes.

export async function render({ query }) {
  const at = {
    recipe: profile(query.get('recipe')) || activeDuties().map((d) => profile(d.profile_id)).find((p) => p?.spectrum_sweep) || sweeps()[0],
    radio: query.get('radio') || shownRadio(), hz: Number(query.get('hz')) || 0, span: spans[query.get('span')] ? query.get('span') : '24h', end: Date.parse(query.get('end')) || 0,
  };
  let data;
  const head = h('div', {});
  const tools = h('div', { class: 'actions' });
  const asks = link('#/station', 'Ask about it', '', 'agent');
  const body = h('div', {});
  const graph = trend(() => ({
    from: data.from, to: data.to, points: data.found.points, gaps: data.gaps, cadence: data.cadence,
    typical: data.found.typical && [data.found.typical.low, data.found.typical.high],
    rise: data.found.shift?.since >= data.from ? data.found.shift.since : null,
  }));
  const coverage = ribbon(() => data);

  let turn = 0;
  async function move(step) {
    Object.assign(at, step);
    const mine = ++turn;
    tools.setAttribute('aria-busy', 'true');
    try {
      const next = await load(at);
      if (mine !== turn) return;
      data = next;
      at.hz = data.hz;
      const q = new URLSearchParams({ recipe: at.recipe.id, hz: at.hz, span: at.span, ...(several() && { radio: at.radio }), ...(at.end && { end: new Date(at.end).toISOString() }) });
      history.replaceState(null, '', `#/history?${q}`);
      draw();
    } catch (err) {
      if (mine === turn) swap(body, alarm(err.message));
    } finally {
      tools.removeAttribute('aria-busy');
    }
  }

  const later = button('Later', () => {
    const end = data.to + spans[at.span] / 2;
    move({ end: end >= now() ? 0 : end });
  }, { disabled: true });
  const pickers = h('div', { class: 'actions' });
  swap(tools, button('Earlier', () => move({ end: data.to - spans[at.span] / 2 })), later,
    choice('Period', Object.keys(spans).map((k) => ({ value: k, label: k.replace(/(\d+)/, '$1 ') })), at.span, (k) => move({ span: k })));

  function draw() {
    const mhz = at.hz ? megahertz(at.hz) : '';
    swap(head, page(`History / ${title(at.recipe?.id)}`, mhz ? `${mhz} MHz over time` : 'History'));
    head.firstChild.append(tools);
    if (at.hz && canAsk()) tools.append(asks);
    asks.href = `#/station?ask=${at.hz}`;
    later.disabled = !at.end;
    swap(pickers,
      sweeps().length > 1 && select('Recipe', sweeps().map((p) => [p.id, p.title || p.id]), at.recipe.id, (id) => move({ recipe: profile(id), hz: 0 })),
      several() && select('Radio', state.radios.map((r) => [r.id, r.name]), at.radio, (radio) => move({ radio })),
      data.peaks.length > 0 && select('Frequency', data.peaks.map((p) => [String(p), `${megahertz(p)} MHz · ${bandAt(p).title}`]), String(at.hz), (hz) => move({ hz: Number(hz) })));
    swap(body, h('div', { class: 'split' },
      h('div', { class: 'stack' }, card({ is: 'measured' }, numbers(), h('hr'), data.found.points.length ? plot() : h('p', { class: 'soft' }, 'No comparable sweep is stored for this period. The timeline below says what is known.')),
        card({ is: ['station', 'When it looked'] }, h('header', {}, h('h2', {}, 'Coverage'), h('span', { class: 'dim small' }, `${when(data.from)} – ${when(data.to)} ${zone()}`)), coverage),
        card({ is: 'measured' }, h('h2', {}, 'Findings'), h('ul', { class: 'list', 'data-testid': 'findings' }, findings()))),
      h('div', { class: 'stack' }, card({ is: ['act', 'Choose'] }, h('h2', {}, 'Show'), pickers), basis())));
    graph.redraw();
    coverage.redraw();
  }

  const plot = () => [h('header', { class: 'under-chart' }, h('h2', {}, 'Level · dB'), h('div', { class: 'keys' }, h('span', {}, h('i'), 'Measured'), data.found.typical && h('span', {}, h('i', { class: 'typical' }), 'Typical range'), data.gaps.length > 0 && h('span', {}, 'Hatched: no reading'))), graph];

  function numbers() {
    const { found } = data;
    return h('div', { class: 'stats' }, h('div', {}, h('span', { class: 'soft' }, 'Latest level'), h('strong', {}, found.now ? db(found.now.db) : 'None')),
      h('div', {}, h('span', { class: 'soft' }, 'Change from typical'), h('strong', { class: Math.abs(found.change) >= 6 ? 'up' : '', 'data-testid': 'change' }, found.typical ? change(found.change) : 'Not known yet')),
      h('div', {}, h('span', { class: 'soft' }, data.expected ? 'Scheduled sweeps recorded' : 'Sweeps recorded'), h('strong', {}, data.expected ? `${data.recorded} of ${data.expected}` : data.recorded)));
  }

  function findings() {
    const { found, gaps } = data;
    const item = (tone, mark, name, text, time) => h('li', {}, h('span', { class: `mark ${tone}` }, icon(mark)), h('div', {}, h('strong', {}, name), h('span', { class: 'soft' }, text)), h('span', { class: 'mono dim' }, time));
    const s = found.shift;
    const list = [...found.jumps].reverse().slice(0, 12).map((j) => item(j.up ? 'good' : 'warn', 'pulse', `The level ${j.up ? 'rose' : 'fell'} by ${db(Math.abs(j.after - j.before))}`,
      `From ${db(j.before)} to ${db(j.after)}, and it stayed. ${alone(j)}`, when(j.t)));
    list.push(s && item('good', 'pulse', `The level ${s.up ? 'rose above' : 'fell below'} the typical range`, `${plural(s.count, 'consecutive sweep')} through ${when(s.last)}${s.whole ? ', and for as long as the readings compared here go back' : ''}`, `${when(s.since)} – ${clock(s.last)}`));
    for (const g of [...gaps].reverse().slice(0, 12)) {
      const missed = data.duty ? Math.floor((g.to - g.from) / data.cadence) : 0;
      list.push(item('warn', 'warn', `${states[g.state]}: ${gap(g, kindOf(g.receiver_id))}`, `${missed ? `About ${plural(missed, 'scheduled sweep')} missed. ` : ''}Signals during this time are unknown.`, `${when(g.from)} – ${clock(g.to)} · ${span(g.to - g.from)}`));
    }
    if (gaps.length > 12) list.push(h('li', { class: 'soft' }, `${gaps.length - 12} earlier gaps are in the timeline.`));
    if (!list.some(Boolean)) list.push(h('li', { class: 'soft' }, found.points.length ? 'Nothing stands out: the level stayed in its usual range and the station watched the whole time.' : 'Nothing to report for this period.'));
    return list;
  }

  const alone = (j) => (!j.of ? '' : j.with ? `${j.with} of ${plural(j.of, 'other signal')} here jumped at the same time.` : 'No other signal here jumped with it.');

  // explanation answers for the numbers beside it. The station compares the newest sweep with
  // those just before it, and the numbers compare with those before the period.
  function explanation() {
    const { found, changed } = data;
    const out = [];
    if (changed) out.push(note(changed.explained ? 'Explained' : 'Not explained', changed.detail, changed.explained ? 'good' : 'warn'));
    if (found.jumps.length > 1) out.push(note('Not explained', `The level jumped ${found.jumps.length} times in this period. The station recorded nothing that explains it.`, 'warn'));
    if (!changed && Math.abs(found.change) >= 6) {
      out.push(note('Different from the typical level', `${data.compared ? 'Next to the sweeps just before it, the newest one is not unusual. It is ' : 'The newest sweep is '}${db(Math.abs(found.change))} ${found.change > 0 ? 'above' : 'below'} the typical level, which comes from the sweeps named here.`, 'warn'));
    }
    return h('div', { class: 'stack', 'data-testid': 'explanation' }, out.length ? out : note('Nothing to explain', 'The newest sweep shows no large change here. Power readings alone never say who transmitted.'));
  }

  function basis() {
    const { found } = data;
    const first = found.reference[0];
    return card({ is: 'measured' }, h('h2', {}, 'Compare readings'), found.typical
      ? facts([['Compared with', found.within ? 'First half of this period' : plural(found.reference.length, 'earlier sweep')], ['From', when(first.t)], ['To', when(found.reference.at(-1).t)],
        ['Typical range', `${db(found.typical.low)} to ${db(found.typical.high)}`], ['Typical level', db(found.typical.mid)], ['Settings', 'Matched', 'good']])
      : note('Building a baseline', `A typical range needs ${ENOUGH} comparable sweeps from before this period. There are ${found.reference.length}.`),
    found.within && h('p', { class: 'dim small' }, 'There are too few sweeps from before this period.'), found.typical && h('p', { class: 'dim small' }, 'The typical range holds 8 of 10 earlier readings. The typical level is the middle one.'),
    found.left > 0 && h('p', { class: 'dim small' }, `${plural(found.left, 'sweep')} with other settings left out.`), data.more && h('p', { class: 'dim small' }, 'Only the newest part of this period is drawn.'), h('hr'),
    explanation(), h('hr'),
    link(`#/plan?hz=${at.hz}`, 'Plan a follow-up', 'primary wide', 'plus'), h('p', { class: 'dim small' }, 'Planning does not use the receiver.'));
  }

  await move({});
  if (!data) throw new Error('The history could not be loaded.');
  return { el: h('div', {}, head, body) };
}

async function load(at) {
  const to = at.end || Math.floor(now());
  const from = to - spans[at.span];
  const recipe = at.recipe?.id;
  const [covered, window, before] = await Promise.all([
    get('/v1/coverage', { from: new Date(from).toISOString(), to: new Date(to).toISOString(), receiver_id: at.radio }),
    recipe ? spectraOf(recipe, { from, to, radio: at.radio, most: MOST }) : [], recipe ? spectraOf(recipe, { to: from, radio: at.radio }) : [],
  ]);
  const coverage = parse(covered);
  const own = window.filter((s) => s.source === 'profile_default');
  const latest = own.at(-1) || before.at(-1);
  const hz = at.hz || (latest && notable(latest, usual(before.filter((s) => s.levels.length === latest.levels.length)))?.hz) || 0;
  const peaks = latest ? strongest(latest, 12).map((p) => p.hz) : [];
  if (hz && !peaks.includes(hz)) {
    const near = peaks.findIndex((p) => Math.abs(p - hz) < 3 * latest.binHz);
    if (near >= 0) peaks.splice(near, 1);
    peaks.push(hz);
  }
  const duty = activeDuties().find((d) => d.profile_id === recipe);
  const cadence = (duty?.cadence_seconds || 3600) * 1000;
  // Time before the station existed was never scheduled.
  const known = coverage.segments.filter((g) => g.state !== 'no_record').reduce((sum, g) => sum + g.to - g.from, 0);
  const recorded = own.length;
  const changes = latest ? await changesOf(latest.id).catch(() => null) : null;
  const changed = changes?.changes.find((c) => c.subject === 'signal' && Math.abs(c.frequency_hz - hz) < Math.max(100_000, 2 * latest.binHz));
  const found = follow(hz, own, before);
  const alike = own.filter((s) => comparable(s, latest));
  const others = peaks.filter((p) => p !== hz).map((p) => jumps(alike.map((s) => ({ t: s.from, db: levelAt(s, p) }))));
  found.jumps = company(jumps(found.points), others, cadence);
  return {
    ...coverage, changed, compared: changes?.state === 'compared', hz, peaks: peaks.sort((a, b) => a - b), duty, cadence, more: window.more, recorded,
    expected: duty && !window.more ? Math.max(recorded, Math.round(known / cadence)) : 0,
    found, gaps: outages(coverage.segments, blind),
  };
}
