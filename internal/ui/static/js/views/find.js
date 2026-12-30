// Finds a kind of signal by name, frequency or group, says what to expect, and opens the
// view that suits it. Only the buttons on a kind, and the reception check, use the receiver.
import { h, narrow, region, swap } from '../lib/dom.js';
import { guideTo, readers, reading, reads, soundOf } from '../lib/bands.js';
import { channelsIn } from '../lib/channels.js';
import { spectrumOf } from '../lib/spectra.js';
import { extent, hertz, span as time } from '../lib/format.js';
import { get } from '../lib/api.js';
import { speaker } from '../lib/sound.js';
import { tube } from '../lib/tube.js';
import { activeDuties, can, isOwner, state } from '../lib/store.js';
import { anywhereCard } from '../parts/anywhere.js';
import { alarm, badge, card, facts, link, note, page, select } from '../parts/fields.js';
import { antennaCard, blockedScan, checkCard, eases, ranks, receptionFacts, row, scanning, span, strongestOf } from '../parts/found.js';
import { blockedListening, blockedLive, goLive, listenButton, listenNote, listenTo, trouble } from '../parts/golive.js';
import { kinds } from '../parts/messages.js';
import { lookButton, passes } from '../parts/pictures.js';
import { blockedWatching, watchButton, watchNote, watchTelevision } from '../parts/screen.js';
import { schedule } from './recipes.js';

const chosen = { q: '', group: '' }; // Kept while someone looks at one kind and comes back.
const fits = { fits: 'Made for this range', partly: 'Made for part of this range', outside: 'Not made for this range', unknown: 'Not known if made for this range' };

export async function render(params) {
  const found = await get('/v1/finder');
  state.finds = found.entries;
  if (params.query.has('q')) chosen.q = params.query.get('q');
  if (!params.rest[0]) return list(found, params.again);
  const entry = found.entries.find((e) => e.id === params.rest[0]);
  return entry ? await one(entry, found, params.again) : { el: h('div', {}, page('Find', 'Unknown kind of signal'), alarm('The station has no such entry.'), link('#/find', 'All kinds')) };
}

function list(found, again) {
  let entries = found.entries;
  const results = h('div', { class: 'stack results' });
  const check = checkCard(found, { id: found.check.profile_id, spectrum_sweep: { start_hz: 1e6, stop_hz: 6e9 } }, again);
  const anywhere = anywhereCard(found.check);

  function draw() {
    const shown = entries.filter((e) => !chosen.group || e.group === chosen.group);
    swap(results, Object.entries(ranks).map(([rank, [name, text]]) => {
      const some = shown.filter((e) => e.rank === rank);
      if (!some.length) return null;
      const title = [h('h2', {}, name), h('p', { class: 'soft small' }, text)];
      const rows = h('ul', { class: 'list finds' }, some.map(row));
      // What needs more than most people have stays folded, unless someone asked for it.
      if (rank === 'needs_more') return card({ is: ['heard', 'Kinds of signals'] }, h('details', { open: Boolean(chosen.q.trim() || chosen.group) }, h('summary', { 'data-testid': 'more' }, `${name}: ${some.length}`), title[1], rows));
      if (rank === 'worth_a_try' && narrow() && !chosen.q.trim() && !chosen.group) return card({ is: ['heard', 'Kinds of signals'] }, h('details', {}, h('summary', { 'data-testid': 'worth-a-try' }, `${name}: ${some.length}`), title[1], rows));
      return card({ is: ['heard', 'Kinds of signals'] }, h('header', {}, h('div', {}, title), badge('', String(some.length))), rows);
    }), !shown.length && card({ is: 'know' }, h('h2', {}, 'Nothing fits'), h('p', { class: 'soft' }, 'Try another word, or a frequency such as 162.55. A HackRF receives from 1 MHz to 6 GHz.')));
  }

  let turn = 0;
  async function search() {
    const mine = ++turn;
    chosen.q = field.value;
    const q = field.value.trim();
    try {
      const next = q ? (await get('/v1/finder', { q })).entries : found.entries;
      if (mine !== turn) return;
      entries = next;
      draw();
    } catch (err) { if (mine === turn) swap(results, alarm(err.message)); }
  }
  let timer = 0;
  const field = h('input', { type: 'text', value: chosen.q, maxlength: 100, placeholder: 'Ships, weather, 1090, 2.4 GHz', oninput: () => { clearTimeout(timer); timer = setTimeout(search, 200); } });
  const groups = [['', 'Everything'], ...found.groups.filter((g) => found.entries.some((e) => e.group === g.id)).map((g) => [g.id, g.title])];
  draw();
  if (chosen.q) search();
  return {
    el: h('div', {}, page('Find / known kinds of signals', 'What do you want to receive?', link('#/recipes', 'Your recipes', '', 'recipes')),
      h('div', { class: 'split side-first' }, h('div', { class: 'stack' }, card({ is: ['act', 'Choose'], class: 'search' }, h('div', { class: 'filters' }, h('label', { class: 'field' }, h('span', {}, 'Search'), field), select('Group', groups, chosen.group, (g) => { chosen.group = g; draw(); })),
        h('p', { class: 'dim small' }, `By name or frequency. The table follows the rules of the ${found.region}. Searching does not use the receiver.`)), results),
      h('div', { class: 'stack' }, check.el, anywhere.el, antennaCard(found.antenna, again)))),
    update: () => [check, anywhere].forEach((c) => c.update()),
    close: () => clearTimeout(timer),
  };
}

async function one(entry, found, again) {
  let e = entry;
  const { recipe, decoder } = e;
  let here = true;
  let silent = false;
  // After a scan only what it changes is drawn again, so that its result stays on the screen.
  const look = async () => {
    e = (await get('/v1/finder')).entries.find((other) => other.id === e.id) || e;
    await judge();
    [reception, live].forEach((r) => r.update());
  };
  const scan = scanning(recipe, 'Scan once', look);
  // The click also allows the sound that follows a few seconds later.
  const seek = scanning(recipe, 'Find a station and play it', async () => {
    await look();
    if (!here) return;
    silent = e.reception.state !== 'active' || !strongestOf(e);
    if (silent) live.update();
    else await listenTo(strongestOf(e));
  }, { tone: 'primary', mark: 'sound', before: () => { silent = false; speaker.on(); } });
  const tv = e.signal_type === 'tv_broadcast';
  // Only a block that fills a channel is a station. One line in it is the strongest signal at times, and nothing to watch.
  let block = 0;
  const strongestTv = () => block;
  const judge = async () => {
    const id = tv && ['active', 'earlier'].includes(e.reception.state) && e.reception.observation_id;
    const frame = id && await spectrumOf(await get(`/v1/observations/${id}`));
    block = (frame && channelsIn(frame)[0]) || 0;
  };
  await judge();
  const seekTv = tv && scanning(recipe, 'Find a channel and watch it', async () => {
    await look();
    if (!here) return;
    silent = e.reception.state !== 'active' || !strongestTv();
    if (silent) live.update();
    else await watchTelevision(strongestTv());
  }, { tone: 'primary', mark: 'screen', before: () => { silent = false; tube.expect(); } });
  const space = decoder?.iss_sstv;
  const read = decoder && scanning(decoder, `${space ? 'Look' : `Read ${readers(decoder)}`} for ${time(reading(decoder).seconds * 1000)}`, look, { tone: space ? '' : 'primary' });
  const readLive = decoder && region({ class: 'stack' }, () => blockedLive(decoder), () => [h('div', {}, space ? lookButton(space.frequency_hz) : goLive(decoder, `Read ${readers(decoder)} live`, '')), !space && blockedLive(decoder) && h('p', { class: 'soft small' }, blockedLive(decoder))]);
  const reception = region({ class: 'stack', 'data-testid': 'reception' }, () => e.reception, () => receptionFacts(e));
  const live = region({ class: 'stack' }, () => [strongestOf(e), strongestTv(), silent, blockedLive(recipe), blockedListening(), blockedWatching(), trouble(), state.profiles.length], () => [
    strongestOf(e) > 0 && [h('div', { class: 'actions' }, listenButton(strongestOf(e))), listenNote()],
    tv && [strongestTv() ? h('div', { class: 'actions' }, watchButton(strongestTv())) : !blockedWatching() && seekTv, watchNote(),
      silent && h('p', { role: 'status', 'data-testid': 'nothing-to-play' }, 'No channel stood out in this range, so there is nothing to watch. A better place for the antenna may help. Live lists the channels that arrived before.')],
    e.view === 'player' && !strongestOf(e) && [!blockedListening() && seek, listenNote(),
      silent && h('p', { role: 'status', 'data-testid': 'nothing-to-play' }, 'No station stood out, so there is nothing to play. A better place for the antenna may help.')],
    e.view !== 'player' && (blockedLive(recipe) || trouble()) && h('p', { class: 'soft small' }, blockedLive(recipe) || trouble()),
    h('div', {}, goLive(recipe, tv || space ? 'See the signal live' : 'Go live', e.view === 'player' || decoder || tv ? '' : 'primary'))]);
  const technical = e.signal_type && guideTo(e.signal_type).technical;
  const { gains } = recipe.spectrum_sweep;
  const regular = (p) => schedule(p, activeDuties().filter((d) => d.profile_id === p.id), again);
  return {
    el: h('div', {}, page(`Find / ${found.groups.find((g) => g.id === e.group)?.title || ''}`, e.title, link('#/find', 'All kinds'), link(`#/records?find=${e.id}`, 'Past records', '', 'records')),
      h('div', { class: 'split' }, h('div', { class: 'stack' },
        card({ is: 'know', 'data-testid': 'expect' }, h('header', {}, h('h2', {}, 'What to expect'), h('span', { class: 'mono dim' }, span(e))), h('p', {}, e.about), h('div', { class: 'guide' },
          h('p', {}, h('strong', {}, 'What it looks like. '), e.look), h('p', {}, h('strong', {}, 'When. '), e.when), h('p', {}, h('strong', {}, 'What it takes. '), e.needs), h('p', {}, h('strong', {}, 'What you get. '), e.output),
          e.view !== 'player' && h('p', { 'data-testid': 'silent' }, h('strong', {}, 'Can I hear it? '), soundOf(e.signal_type))),
        technical && h('details', { class: 'small' }, h('summary', {}, 'Technical details'), h('p', { class: 'soft' }, technical))),
        e.view === 'messages' && !decoder && note('Reading these messages is not available yet', 'You can see when something is sent, and how strongly.', '', 'info'),
        e.view === 'pictures' && !decoder && note('No radio here can receive the pictures now', 'It takes a HackRF or an RTL-SDR, and the newest container of the station. You can still see when something is sent.', '', 'info'),
        space && card({ is: 'act', 'data-testid': 'space' }, h('h2', {}, 'Look for the pictures'), passes(), h('div', { class: 'actions starts' }, readLive, read)),
        read && !space && card({ is: 'act' }, h('h2', {}, 'Read the messages'), h('p', { class: 'soft' }, `${kinds[reads(decoder)].shows} These buttons use the receiver. Live runs until you stop it.`),
          h('div', { class: 'actions starts' }, read, readLive)),
        decoder?.ism_sensors && isOwner() && card({ is: 'act', 'data-testid': 'own-remote' }, h('h2', {}, 'Is one of them yours?'), h('p', { class: 'soft' }, 'Press your own remote a few times, and give it a name. From then on the station recognizes it. The codes of all others stay hidden.'),
          h('div', {}, link(`#/settings/remotes?hz=${decoder.ism_sensors.frequency_hz}`, 'Register my remote', '', 'plus'))),
        card({ is: 'act' }, h('h2', {}, decoder ? 'Look at the signal' : 'Look for it now'), h('p', { class: 'soft' }, 'These buttons use the receiver. Go live runs until you stop it, and is best for signals that come and go. One scan takes a few seconds.'),
          h('div', { class: 'actions starts' }, live, scan)),
        can('manage') && !blockedScan(recipe) && card({ is: ['set', 'Schedule'] }, h('h2', {}, 'Scan it regularly'), h('p', { class: 'soft' }, 'The station then scans it by itself, and tells you what changes.'), regular(recipe)),
        can('manage') && decoder && !space && !blockedScan(decoder) && card({ is: ['set', 'Schedule'] }, h('h2', {}, 'Read the messages regularly'), h('p', { class: 'soft' }, `The station then notes by itself which ${readers(decoder)} are near.`), regular(decoder))),
      h('div', { class: 'stack' }, card({ is: 'heard' }, h('h2', {}, 'Received here'), reception),
        card({ is: 'station', 'data-testid': 'with-antenna' }, h('h2', {}, 'With your antenna'), facts([[found.antenna.name, fits[e.antenna], e.antenna === 'fits' ? 'good' : 'warn'], ['How easy', eases[e.ease]]]), h('p', { class: 'soft' }, e.antenna_advice)),
        card({ is: 'know' }, h('details', {}, h('summary', {}, 'Hardware Truth'), facts([['Scans', extent(recipe)], ['Bin width', hertz(recipe.spectrum_sweep.bin_width_hz)], ['Sweeps in one scan', recipe.spectrum_sweep.sweeps],
          ['Gain', `LNA ${gains.lna_gain_db} dB, VGA ${gains.vga_gain_db} dB`], ['Front-end amp', gains.amp_enabled ? 'on' : 'off'], ['Antenna power', gains.bias_tee_enabled ? 'on, 3.3 V' : 'off'], ['Recipe ID', h('span', { class: 'mono' }, recipe.id)]])))))),
    update: () => [scan, seek, live, read, readLive].forEach((r) => r?.update()),
    close: () => { here = false; },
  };
}
