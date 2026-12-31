// The first page: the chat with the local agent, what is detected now beside it, and the panels below, of which one
// is what the radio measured last, the sweeps before it, and one selected frequency.
import { h, icon, region, swap } from '../lib/dom.js';
import { fault } from '../lib/faults.js';
import { change, db, extent, megahertz, when, zone } from '../lib/format.js';
import { get, Refused } from '../lib/api.js';
import { channel, tvChannel } from '../lib/bands.js';
import { comparable, ENOUGH, levelAt, notable, sameRange, spectraOf, spectrumOf, stopHz, usual, snap } from '../lib/spectra.js';
import { shownRadio } from '../lib/radios.js';
import { activeDuties, advanced, profile, state, title, working } from '../lib/store.js';
import { badge, button, card, choice, facts, link, note, page } from '../parts/fields.js';
import { arranged, asked as askedView } from '../parts/arranged.js';
import { askPanel, canAsk } from '../parts/ask.js';
import { place as kindAt } from '../parts/band.js';
import { goLive, listenButton, listenNote } from '../parts/golive.js';
import { watchButton, watchNote } from '../parts/screen.js';
import { spectrumChart } from '../parts/spectrum.js';
import { blind, parse } from '../parts/timeline.js';
import { askedFresh } from '../lib/fresh.js';
import { rail } from '../parts/rail.js';
import { refreshCard } from '../parts/refresh.js';
import { sideFold } from '../parts/sides.js';
import { strongest } from '../parts/strongest.js';
import { tuning } from '../parts/tuning.js';
import { best, named, visual, visualsFor } from '../parts/visual.js';
import { legend, waterfall } from '../parts/waterfall.js';

const ROWS = 48;

export async function render({ query }) {
  const duties = activeDuties();
  let recipe = profile(query.get('recipe')) || duties.map((d) => profile(d.profile_id)).find((p) => p?.spectrum_sweep) || state.profiles.find((p) => p.spectrum_sweep) || state.profiles[0];
  let first = recipe; // What the person chose.
  const [early, news] = [askedView(), askedFresh()];
  let data = await load(recipe);
  let picked = data.latest && notable(data.latest, data.typical);
  let drawer = null;
  let held = null; // What a discussion chose to show, until someone goes back to the latest.
  let placed = null; // What is shown instead of the spectrum and the waterfall.
  let other = {}; // Which visual that is.
  let touched = 0; // When a person last chose something here.
  let used = 0; // The same, with every click on what is shown.

  const chart = spectrumChart(() => ({
    spectrum: data.latest, picked,
    lines: data.latest ? [data.typical && { levels: data.typical, kind: 'usual' }, { levels: data.latest.levels, kind: 'latest' }].filter(Boolean) : [],
  }), pick, () => (picked ? `Latest sweep. Selected: ${megahertz(picked.hz)} MHz at ${db(picked.db)}` : 'Latest sweep'));
  const map = waterfall(() => ({ spectra: data.rows, gaps: data.gaps, picked }));
  const banner = h('div', {});
  const visuals = h('div', { class: 'stack', 'data-testid': 'visuals' });
  const stage = h('div', { class: 'stack', 'data-testid': 'stage' }, visuals);
  const alone = h('div', {}); // Where the stage is while its place on the board is not in sight.
  const why = h('div', {});
  const side = h('div', { class: 'side' });

  function pick(peak) {
    if (Number.isNaN(peak.db)) return;
    touched = Date.now();
    picked = peak;
    drawPicked();
  }

  // looking is what the person sees, for the agent that they ask.
  function looking() {
    const at = { screen: 'station', panels: !held };
    if (view.on() && !held && !view.home()) return at;
    if (placed) return { ...at, ...other };
    return { ...at, ...(data.latest && { visual: 'spectrum', profile_id: recipe.id }), ...(picked && { frequency_hz: Math.round(picked.hz) }), ...(held?.id && { observation_id: held.id }) };
  }
  const agent = askPanel({ show, main: true, looking, chosen: () => touched });
  const discuss = (hz) => agent.about({ frequency_hz: hz }, `${megahertz(hz)} MHz`);
  const selected = h('div', {});
  // follow a signal of the list: in the spectrum that is there, or in the newest scan that covers it.
  const signals = strongest({ chosen: () => picked?.hz, choose: (hz) => {
    if (placed || !(held || view.home()) || !data.latest || hz < data.latest.startHz || hz > stopHz(data.latest)) return void show({ frequency_hz: hz });
    pick(snap(data.latest, hz));
    chart.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
  } });
  function drawPicked() {
    chart.redraw();
    map.redraw();
    swap(selected, picked && data.latest && frequency());
    signals.update();
  }

  function frequency() {
    const typical = data.typical ? levelAt(data.latest, picked.hz, data.typical) : NaN;
    const off = picked.db - typical;
    return h('section', { class: 'selected', 'data-testid': 'selected', 'aria-label': 'Selected frequency' }, h('div', {}, h('p', { class: 'says' }, 'Selected frequency'), h('p', { class: 'big' }, megahertz(picked.hz, data.latest.binHz), h('small', {}, ' MHz'))),
      h('div', {}, facts([['Latest level', db(picked.db)], ['Typical level', data.typical ? db(typical) : 'Not known yet'], data.typical && ['Difference', change(off), Math.abs(off) >= 6 ? 'data' : '']])),
      h('div', {}, channel(picked.hz) > 0 && [listenButton(channel(picked.hz)), listenNote()], tvChannel(picked.hz) && [watchButton(picked.hz), watchNote()],
      link(`#/history?recipe=${recipe.id}&hz=${picked.hz}&span=6h`, 'Inspect change', 'wide', 'arrow'),
      canAsk() && button(`Ask about ${megahertz(picked.hz, data.latest.binHz)} MHz`, () => discuss(picked.hz), { tone: 'wide', mark: 'agent' })),
      h('div', { class: 'all' }, kindAt(picked.hz)));
  }

  function drawSide() {
    swap(tuner, drawer?.el);
  }
  const tuner = h('div', { class: 'tuner' });
  const receivers = rail({ recipe: () => recipe, last: () => data.latest?.to, chosen: () => reload() });

  function tune() {
    if (drawer) return shut();
    drawer = tuning(recipe, { close: shut, dirty: showBanner });
    drawSide();
    return drawer.el.scrollIntoView({ block: 'nearest' });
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
      swap(visuals, card({ is: 'measured' }, h('h2', {}, 'No reading yet'), h('p', { class: 'soft' }, working()
        ? 'The first sweep of this recipe will appear here as soon as it is saved.' : `${fault(state.station.receiver.reason).title}. Nothing has been measured.`),
      h('hr'), h('div', { class: 'actions' }, link('#/setup', 'Set up this station', 'primary'), link('#/health', 'Station health'))));
      return;
    }
    const older = data.rows[0];
    swap(visuals, card({ is: 'measured' }, h('header', {}, h('div', { class: 'actions' }, h('h2', {}, recipe.title || recipe.id), badge('', extent(recipe))),
      h('div', { class: 'keys' }, h('span', {}, h('i'), latestIsManual() ? 'Latest sweep (override)' : held?.id ? 'This record' : 'Latest sweep'), data.typical && h('span', {}, h('i', { class: 'usual' }), 'Typical level'))),
    h('div', { class: 'under-chart label' }, h('span', {}, 'Relative power · ', h('span', { class: 'exact' }, 'dB')), h('span', {}, `${when(data.latest.to, true)} ${zone()}`)), chart,
    h('div', { class: 'under-chart dim small' }, h('span', {}, data.typical ? `Typical: the middle level of ${data.reference} earlier sweeps with the same settings` : `Building a baseline: ${data.reference} of ${ENOUGH} comparable sweeps`), h('span', {}, 'Frequency (MHz)')), selected,
    h('hr'), h('header', {}, h('div', { class: 'actions' }, h('h2', {}, 'Waterfall'), h('span', { class: 'dim' }, `${data.rows.length} stored ${data.rows.length === 1 ? 'sweep' : 'sweeps'} since ${when(older.from)}`)), legend()), map,
    h('p', { class: 'dim small' }, 'Newest sweep at the top. A labeled band is time when nothing could be measured.')));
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
  // waterfall are, and brings them back without one.
  const pointers = ({ visual: name, frequency_hz: hz, observation_id: id, kind }) => ({ visual: name, ...(hz && { frequency_hz: hz }), ...(id && { observation_id: id }), ...(kind && { kind }) });
  function place(visual, shows = null) {
    other = shows ? pointers(shows) : {};
    stage.style.minHeight = visual ? `${stage.offsetHeight}px` : '';
    placed?.close();
    placed = visual;
    settle();
    swap(stage, visual ? visual.el : visuals);
    // What is below is about the spectrum that is not shown now.
    drawSide();
  }
  const shownFor = (text) => swap(why, h('div', { class: 'note shown', 'data-testid': 'shown', role: 'status' }, icon('agent'), h('p', {}, `Shown for the discussion: ${text}`),
    button(view.on() ? 'Back to the panels' : 'Back to the latest', back, { tone: 'small' })));

  // place another visual than the spectrum and the waterfall of a recipe, if the station has data for it.
  async function showOther(look) {
    const found = look.page ? look : best(await visualsFor(look));
    if (!found?.ready) return void swap(why, note('Not in the visuals', found?.missing || 'Nothing is recorded yet.', 'warn', 'info'));
    const next = await visual(found, (now) => { touched = Date.now(); other = pointers(now); shownFor(named(now)); });
    if (drawer) shut();
    held = { id: 'other' };
    place(next, found);
    shownFor(named(found));
    why.scrollIntoView({ block: 'start', behavior: 'smooth' });
  }

  // show puts what a discussion is about into the visuals: a record, a recipe or a frequency.
  // It never uses the receiver.
  async function show(look) {
    const { observation_id: id, profile_id: wanted, frequency_hz: hz } = look;
    const covers = (p) => p?.spectrum_sweep && (!hz || (hz >= p.spectrum_sweep.start_hz && hz <= p.spectrum_sweep.stop_hz));
    const missing = (text) => swap(why, note('Not in the visuals', text, 'warn', 'info'));
    touched = Date.now();
    busy = true;
    try {
      if (look.visual && !['spectrum', 'waterfall'].includes(look.visual)) return void await showOther(look);
      const o = id && await get(`/v1/observations/${id}`);
      const next = o ? profile(o.profile.id) || o.profile : wanted ? profile(wanted) : [recipe, ...duties.map((d) => profile(d.profile_id)), ...state.profiles].find(covers);
      if (o && !next.spectrum_sweep && (o.decoded || o.recordings?.length)) return void await showOther(look);
      if (!covers(next)) return void missing(hz ? `No scan here covers ${megahertz(hz)} MHz.` : 'It has no levels to draw.');
      const found = await load(next, o);
      if (!found.latest) return void missing(o ? 'The station no longer keeps the levels of that record.' : `Nothing is recorded with ${title(next.id)} yet.`);
      if (drawer) shut();
      place(null);
      [recipe, data, held] = [next, found, { id }];
      picked = hz ? snap(data.latest, hz) : notable(data.latest, data.typical);
      shownFor([title(recipe.id), o && `record of ${when(o.started_at, true)}`, hz && `${megahertz(hz)} MHz`].filter(Boolean).join(', '));
      drawHead();
      draw();
      why.scrollIntoView({ block: 'start', behavior: 'smooth' });
    } catch (err) {
      missing(err instanceof Refused && err.status === 404 ? 'That record is gone.' : err.message);
    } finally { busy = false; }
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

  // An arranged view stands in place of the usual one. What a discussion shows for a moment comes before both.
  const view = arranged({ busy: () => (drawer ? Infinity : Math.max(touched, used)), changed: (news) => {
    if (news) {
      [touched, used] = [0, 0];
      if (held) { held = null; place(null); swap(why); }
    }
    settle();
    follow();
    drawHead();
  } });
  // settle puts the stage where it belongs: to its place on the board, or before the board for as long as a
  // discussion shows something and the board is arranged.
  function settle() {
    const home = view.home()?.body;
    const before = Boolean(held) && (view.on() || !home);
    const into = before || !home ? alone : home;
    if (stage.parentNode !== into) view.move(into, stage);
    [alone.hidden, view.el.hidden] = [!before && Boolean(home || view.on()), before];
  }
  // follow shows the band that the panel on the board names, unless someone chose another recipe since.
  let band = '';
  function follow() {
    const p = view.home()?.p;
    const now = p?.from_hz ? `${p.from_hz}-${p.to_hz}` : '';
    const was = band;
    band = now;
    const covers = (one) => one?.spectrum_sweep?.start_hz === p.from_hz && one.spectrum_sweep.stop_hz === p.to_hz;
    if (!now || now === was || !view.on() || held || covers(recipe)) return;
    [recipe, picked] = [state.profiles.find(covers), null];
    first = recipe;
    reload().catch(() => {});
  }
  for (const what of ['pointerdown', 'keydown']) [alone, view.el].forEach((el) => el.addEventListener(what, () => { used = Date.now(); }));

  const here = refreshCard();
  const live = region({}, () => [recipe?.id], () => recipe && goLive(recipe));
  const head = h('div', { class: 'monitor' });
  const drawHead = () => live.update() || swap(head, page(`${state.station.station_id} / ${recipe?.id || 'no recipe'}`, 'Station monitor',
    view.opener, (!view.on() || view.home()) && duties.length > 1 && choice('Recipe shown', duties.map((d) => ({ value: d.profile_id, label: title(d.profile_id) })), recipe.id, async (id) => {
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
  swap(side, tuner, here, signals, receivers.el);
  const aside = sideFold(side);
  drawHead();
  draw();
  await Promise.all([view.start(early), here.start(news), signals.start()]); // So that the usual page does not flash up before another view.
  aside.update();
  settle();
  const asked = Number(query.get('ask'));
  if (asked && canAsk()) requestAnimationFrame(() => discuss(asked));
  return {
    el: h('div', {}, head, banner, h('div', { class: 'split first' }, agent.el, side, h('div', { class: 'stack board' }, why, alone, view.el))),
    update() {
      here.update();
      aside.update();
      signals.update();
      agent.update();
      receivers.update();
      view.update();
      drawer?.update();
      placed?.update();
      if (!busy && !held?.id && !state.silentSince && seen !== state.latest?.id) {
        seen = state.latest?.id;
        reload().catch(() => { seen = null; });
      }
    },
    close() { drawer?.close(); placed?.close(); agent.close(); signals.close(); receivers.close(); view.close(); },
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
  const covered = await get('/v1/coverage', { from: new Date(from).toISOString(), to: new Date(to).toISOString(), receiver_id: radio });
  const coverage = parse(covered);
  return { latest, rows, typical: usual(alike), reference: alike.length, gaps: coverage.segments.filter((g) => blind.includes(g.state) && g.to - g.from > 60_000) };
}
