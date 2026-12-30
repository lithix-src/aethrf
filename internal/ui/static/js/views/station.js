// What the radio measured last, the sweeps before it, and one selected frequency.
import { h, icon, region, swap, ticking } from '../lib/dom.js';
import { fault } from '../lib/faults.js';
import { change, db, every, extent, megahertz, span, tail, when, zone } from '../lib/format.js';
import { get, Refused } from '../lib/api.js';
import { channel, tvChannel } from '../lib/bands.js';
import { comparable, ENOUGH, levelAt, notable, sameRange, spectraOf, spectrumOf, stopHz, strongest, usual, snap } from '../lib/spectra.js';
import { several, shownRadio } from '../lib/radios.js';
import { activeDuties, advanced, now, profile, simulated, state, title, waiting, working } from '../lib/store.js';
import { badge, button, card, choice, facts, link, note, page } from '../parts/fields.js';
import { askPanel, canAsk } from '../parts/ask.js';
import { changesCard, changesOf } from '../parts/changes.js';
import { about as bandAbout, place as kindAt } from '../parts/band.js';
import { goLive, listenButton, listenNote } from '../parts/golive.js';
import { carryOut } from '../parts/players.js';
import { watchButton, watchNote } from '../parts/screen.js';
import { spectrumChart } from '../parts/spectrum.js';
import { blind, parse } from '../parts/timeline.js';
import { radioField, radioList } from '../parts/radios.js';
import { voiceState } from '../parts/voice.js';
import { tuning } from '../parts/tuning.js';
import { best, named, visual, visualsFor } from '../parts/visual.js';
import { legend, waterfall } from '../parts/waterfall.js';

const ROWS = 48;

export async function render({ query }) {
  const duties = activeDuties();
  let recipe = profile(query.get('recipe')) || duties.map((d) => profile(d.profile_id)).find((p) => p?.spectrum_sweep) || state.profiles.find((p) => p.spectrum_sweep) || state.profiles[0];
  let first = recipe; // What the person chose.
  let data = await load(recipe);
  let picked = data.latest && notable(data.latest, data.typical);
  let drawer = null;
  let held = null; // What a discussion chose to show, until someone goes back to the latest.
  let placed = null; // What is shown instead of the spectrum and the waterfall.
  let touched = 0; // When a person last chose something here.

  const chart = spectrumChart(() => ({
    spectrum: data.latest, picked,
    lines: data.latest ? [data.typical && { levels: data.typical, kind: 'usual' }, { levels: data.latest.levels, kind: 'latest' }].filter(Boolean) : [],
  }), pick, () => (picked ? `Latest sweep. Selected: ${megahertz(picked.hz)} MHz at ${db(picked.db)}` : 'Latest sweep'));
  const map = waterfall(() => ({ spectra: data.rows, gaps: data.gaps, picked }));
  const signals = h('div', { class: 'signals', 'data-testid': 'signals' });
  const banner = h('div', {});
  const visuals = h('div', { class: 'stack', 'data-testid': 'visuals' });
  const stage = h('div', { class: 'stack', 'data-testid': 'stage' }, visuals);
  const more = h('div', { class: 'stack' });
  const why = h('div', {});
  const side = h('div', { class: 'stack' });

  function pick(peak) {
    if (Number.isNaN(peak.db)) return;
    touched = Date.now();
    picked = peak;
    drawPicked();
  }

  const agent = askPanel({ show, act });
  const discuss = (hz) => agent.about({ frequency_hz: hz }, `${megahertz(hz)} MHz`);
  const selected = h('div', {});
  function drawPicked() {
    chart.redraw();
    map.redraw();
    swap(signals, data.latest && strongest(data.latest, 10).sort((a, b) => a.hz - b.hz).map((p) => h('button', {
      type: 'button', 'aria-pressed': String(picked && Math.abs(p.hz - picked.hz) < 2 * data.latest.binHz), onclick: () => pick(p),
    }, `${megahertz(p.hz, data.latest.binHz)} MHz ${db(p.db)}`)));
    swap(selected, picked && frequency());
  }

  function frequency() {
    const typical = data.typical ? levelAt(data.latest, picked.hz, data.typical) : NaN;
    const off = picked.db - typical;
    return card({}, h('p', { class: 'label' }, 'Selected frequency'), h('p', { class: 'big' }, megahertz(picked.hz, data.latest.binHz), h('small', {}, ' MHz')),
      facts([['Latest level', db(picked.db)], ['Typical level', data.typical ? db(typical) : 'Not known yet'], data.typical && ['Difference', change(off), Math.abs(off) >= 6 ? 'data' : '']]),
      h('hr'), kindAt(picked.hz), channel(picked.hz) > 0 && [listenButton(channel(picked.hz)), listenNote()], tvChannel(picked.hz) && [watchButton(picked.hz), watchNote()],
      h('hr'), link(`#/history?recipe=${recipe.id}&hz=${picked.hz}&span=6h`, 'Inspect change', 'wide', 'arrow'),
      h('p', { class: 'dim small' }, 'Opens stored history. It does not use the receiver.'),
      canAsk() && button(`Ask about ${megahertz(picked.hz, data.latest.binHz)} MHz`, () => discuss(picked.hz), { tone: 'wide', mark: 'agent' }));
  }

  function drawSide() {
    if (drawer) return swap(side, drawer.el);
    return swap(side, receivers, !placed && selected);
  }
  const duty = () => activeDuties().find((d) => d.profile_id === recipe?.id);
  const about = region({}, () => [several() ? state.radios : state.station.receiver, state.station.hold, duty(), waiting().length], () => {
    const rx = state.station.receiver;
    const mine = duty();
    const tone = state.station.hold ? ['bad', 'Held'] : !working() ? ['warn', fault(rx.reason).title] : rx.active_job_id ? ['data', 'Scanning'] : rx.state === 'unknown' ? ['', 'Not used yet'] : ['good', 'Monitoring'];
    const one = !several();
    return [h('header', {}, h('h2', {}, one ? 'Receiver' : 'Receivers'), one && badge(...tone)), radioList(), facts([
      one && ['Device', simulated() ? 'Simulated' : 'HackRF One'], ...(simulated() || !one ? [] : [['Serial ending', tail(rx.hardware_serial || rx.expected_serial)]]),
      ['Standing duty', mine ? mine.id : 'None'], mine && ['Sweeps', every(mine.cadence_seconds)],
      ['Last reading', data.latest ? ticking(() => `${span(now() - data.latest.to)} ago`) : 'None yet', mine?.freshness === 'stale' ? 'warn' : ''],
      mine && ['Next sweep', when(mine.next_due_at, true)],
    ])];
  });
  const talking = voiceState();
  const receivers = card({}, about, talking.el, several() && [h('hr'), radioField(() => reload()), h('p', { class: 'dim small' }, 'The charts show this radio, or the main one. Buttons on this page use it too.')]);

  function tune() {
    if (drawer) return shut();
    drawer = tuning(recipe, { close: shut, dirty: showBanner });
    return drawSide();
  }
  function shut() {
    drawer = null;
    showBanner(false);
    drawSide();
  }
  const latestIsManual = () => data.latest?.source === 'manual_override';
  function showBanner(dirty = drawer?.dirty()) {
    swap(banner, (dirty || latestIsManual()) && h('div', { class: 'override', 'data-testid': 'override-banner', role: 'status' }, icon('warn'),
      h('strong', {}, 'Ephemeral Manual Override'), h('span', {}, dirty ? 'These settings apply to one scan only. No standing duty changes.' : 'The sweep shown used manual settings.'),
      h('code', {}, 'config_source: manual_override')));
  }

  function draw() {
    showBanner();
    drawSide();
    if (!data.latest) {
      swap(more);
      swap(visuals, card({}, h('h2', {}, 'No reading yet'), h('p', { class: 'soft' }, working()
        ? 'The first sweep of this recipe will appear here as soon as it is saved.' : `${fault(state.station.receiver.reason).title}. Nothing has been measured.`),
      h('hr'), h('div', { class: 'actions' }, link('#/setup', 'Set up this station', 'primary'), link('#/health', 'Station health'))));
      return;
    }
    const older = data.rows[0];
    swap(visuals, card({}, h('header', {}, h('div', { class: 'actions' }, h('h2', {}, recipe.title || recipe.id), badge('', extent(recipe))),
      h('div', { class: 'keys' }, h('span', {}, h('i'), latestIsManual() ? 'Latest sweep (override)' : held?.id ? 'This record' : 'Latest sweep'), data.typical && h('span', {}, h('i', { class: 'usual' }), 'Typical level'))),
    h('div', { class: 'under-chart label' }, h('span', {}, 'Relative power · ', h('span', { class: 'exact' }, 'dB')), h('span', {}, `${when(data.latest.to, true)} ${zone()}`)), chart,
    h('div', { class: 'under-chart dim small' }, h('span', {}, data.typical ? `Typical: the middle level of ${data.reference} earlier sweeps with the same settings` : `Building a baseline: ${data.reference} of ${ENOUGH} comparable sweeps`), h('span', {}, 'Frequency (MHz)')),
    h('hr'), h('header', {}, h('div', { class: 'actions' }, h('h2', {}, 'Waterfall'), h('span', { class: 'dim' }, `${data.rows.length} stored ${data.rows.length === 1 ? 'sweep' : 'sweeps'} since ${when(older.from)}`)), legend()), map,
    h('p', { class: 'dim small' }, 'Newest sweep at the top. A labeled band is time when nothing could be measured.')));
    swap(more, changesCard(data.changes, recipe), card({}, h('h2', {}, 'What lives here'), bandAbout(data.latest.startHz, stopHz(data.latest))),
    card({}, h('header', {}, h('h2', {}, 'Strongest signals'), h('span', { class: 'dim small' }, 'Pick one to follow it')), signals));
    drawPicked();
  }

  let busy = false;
  let seen = state.latest?.id;
  async function reload() {
    busy = true;
    try {
      data = await load(recipe);
      if (data.latest) picked = picked ? snap(data.latest, picked.hz) : notable(data.latest, data.typical);
      draw();
    } finally { busy = false; }
  }

  // place puts one other visual, as parts/visual.js makes them, where the spectrum and the
  // waterfall are, and brings them back without one. The chat below stays where it is, unless
  // `near` moves it up to a small player.
  function place(visual, near = false) {
    stage.style.minHeight = visual && !near ? `${stage.offsetHeight}px` : '';
    placed?.close();
    placed = visual;
    more.hidden = Boolean(visual); // It is about the spectrum that is not shown now.
    swap(stage, visual ? visual.el : visuals);
    drawSide();
  }
  const shownFor = (text) => swap(why, h('div', { class: 'note shown', 'data-testid': 'shown', role: 'status' }, icon('agent'), h('p', {}, `Shown for the discussion: ${text}`),
    button('Back to the latest', back, { tone: 'small' })));

  // place another visual than the spectrum and the waterfall of a recipe, if the station has data for it.
  async function showOther(look, asked) {
    const found = look.page ? look : best(await visualsFor(look));
    if (!found?.ready) return void swap(why, note('Not in the visuals', found?.missing || 'Nothing is recorded yet.', 'warn', 'info'));
    const next = await visual(found, (now) => { touched = Date.now(); shownFor(named(now)); });
    if (asked && touched > asked) return void next.close();
    if (drawer) shut();
    held = { id: 'other' };
    place(next);
    shownFor(named(found));
    if (!asked) why.scrollIntoView({ block: 'start', behavior: 'smooth' });
  }

  // show puts what a discussion is about into the visuals: a record, a recipe or a frequency.
  // It never uses the receiver. `asked` is when the question was asked, if nobody clicked:
  // then it leaves alone what a person has chosen since.
  async function show(look, asked) {
    const { observation_id: id, profile_id: wanted, frequency_hz: hz } = look;
    if (asked && touched > asked) return;
    const covers = (p) => p?.spectrum_sweep && (!hz || (hz >= p.spectrum_sweep.start_hz && hz <= p.spectrum_sweep.stop_hz));
    const missing = (text) => swap(why, note('Not in the visuals', text, 'warn', 'info'));
    if (!asked) touched = Date.now();
    busy = true;
    try {
      if (look.visual && !['spectrum', 'waterfall'].includes(look.visual)) return void await showOther(look, asked);
      const o = id && await get(`/v1/observations/${id}`);
      const next = o ? profile(o.profile.id) || o.profile : wanted ? profile(wanted) : [recipe, ...duties.map((d) => profile(d.profile_id)), ...state.profiles].find(covers);
      if (o && !next.spectrum_sweep && (o.decoded || o.recordings?.length)) return void await showOther(look, asked);
      if (!covers(next)) return void missing(hz ? `No scan here covers ${megahertz(hz)} MHz.` : 'It has no levels to draw.');
      const found = await load(next, o);
      if (!found.latest) return void missing(o ? 'The station no longer keeps the levels of that record.' : `Nothing is recorded with ${title(next.id)} yet.`);
      if (asked && touched > asked) return;
      if (drawer) shut();
      place(null);
      [recipe, data, held] = [next, found, { id }];
      picked = hz ? snap(data.latest, hz) : notable(data.latest, data.typical);
      shownFor([title(recipe.id), o && `record of ${when(o.started_at, true)}`, hz && `${megahertz(hz)} MHz`].filter(Boolean).join(', '));
      drawHead();
      draw();
      if (!asked) why.scrollIntoView({ block: 'start', behavior: 'smooth' });
    } catch (err) {
      missing(err instanceof Refused && err.status === 404 ? 'That record is gone.' : err.message);
    } finally { busy = false; }
  }
  // act does what the agent answered with, as if the person had pressed the button for it. What
  // they asked for replaces what is shown.
  async function act(action) {
    try {
      const next = await carryOut(action);
      if (!next) return;
      touched = Date.now();
      if (drawer) shut();
      held = { id: 'other' };
      place(next, true);
      shownFor(action.title);
      why.scrollIntoView({ block: 'start', behavior: 'smooth' });
    } catch (err) { swap(why, note('Not opened', err.message, 'warn', 'info')); }
  }
  async function back() {
    touched = Date.now();
    held = null;
    place(null);
    swap(why);
    recipe = first;
    picked = null;
    drawHead();
    await reload();
  }

  const live = region({}, () => [recipe?.id], () => recipe && goLive(recipe));
  const head = h('div', {});
  const drawHead = () => live.update() || swap(head, page(`${state.station.station_id} / ${recipe?.id || 'no recipe'}`, 'Station monitor',
    duties.length > 1 && choice('Recipe shown', duties.map((d) => ({ value: d.profile_id, label: title(d.profile_id) })), recipe.id, async (id) => {
      touched = Date.now();
      [recipe, first, picked, held] = [profile(id), profile(id), null, null];
      place(null);
      swap(why);
      live.update();
      if (drawer) shut();
      await reload();
    }),
    advanced() && recipe?.spectrum_sweep && button('Tune', tune, { mark: 'tune' }),
    link('#/history', 'View history', '', 'history'), link('#/plan', 'New observation', '', 'plus'), live));
  drawHead();
  draw();
  const asked = Number(query.get('ask'));
  if (asked && canAsk()) requestAnimationFrame(() => discuss(asked));
  return {
    el: h('div', {}, head, banner, h('div', { class: 'split' }, h('div', { class: 'stack' }, why, stage, agent.el, more), side)),
    update() {
      about.update();
      drawer?.update();
      placed?.update();
      if (!busy && !held?.id && !state.silentSince && seen !== state.latest?.id) {
        seen = state.latest?.id;
        reload().catch(() => { seen = null; });
      }
    },
    close() { drawer?.close(); placed?.close(); agent.close(); talking.close(); },
  };
}

// load reads the newest sweeps of a recipe, or those up to the record `o`.
async function load(recipe, o) {
  if (!recipe) return { rows: [], gaps: [] };
  const radio = o ? o.receiver_id : shownRadio();
  const spectra = await spectraOf(recipe.id, { radio, to: o && Date.parse(o.started_at) + 1 });
  if (o && spectra.at(-1)?.id !== o.id) { // A live view is not among them.
    const own = await spectrumOf(o);
    if (!own) return { rows: [], gaps: [] };
    spectra.push({ ...own, from: Date.parse(o.started_at), to: Date.parse(o.ended_at), gains: o.applied_gains, source: o.config_source });
  }
  const latest = spectra.at(-1);
  if (!latest) return { rows: [], gaps: [], reference: 0 };
  const alike = spectra.slice(0, -1).filter((s) => comparable(s, latest));
  const rows = spectra.filter((s) => sameRange(s, latest)).slice(-ROWS);
  const from = rows[0].from;
  const to = Math.max(from + 1000, latest.to);
  const [covered, changes] = await Promise.all([
    get('/v1/coverage', { from: new Date(from).toISOString(), to: new Date(to).toISOString(), receiver_id: radio }),
    changesOf(latest.id).catch(() => null), // The spectrum may just have expired. The rest still counts.
  ]);
  const coverage = parse(covered);
  return { changes, latest, rows, typical: usual(alike), reference: alike.length, gaps: coverage.segments.filter((g) => blind.includes(g.state) && g.to - g.from > 60_000) };
}
