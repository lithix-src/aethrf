// One observation: what was measured, how, for whom, and beside it what anyone made of it.
import { h, swap } from '../lib/dom.js';
import { change, clock, db, extent, hertz, megahertz, plural, span, when, zone } from '../lib/format.js';
import { get, Refused } from '../lib/api.js';
import { hzOf, notable, snap, spectrumOf, strongest } from '../lib/spectra.js';
import { gainWords, radioName, several } from '../lib/radios.js';
import { nextDuty, simulated, state } from '../lib/store.js';
import { alarm, badge, button, card, facts, link, note, page, select, table } from '../parts/fields.js';
import { askPanel, canAsk } from '../parts/ask.js';
import { changesCard, changesOf, list } from '../parts/changes.js';
import { contents } from '../parts/contents.js';
import { highlightsCard, highlightsOf } from '../parts/highlights.js';
import { senders } from '../parts/messages.js';
import { player } from '../parts/player.js';
import { spectrumChart } from '../parts/spectrum.js';
import { origin } from './records.js';

const warnings = {
  gain_mismatch: 'Settings differ — peak values are not directly comparable.', config_source_mismatch: 'One of the two used manual settings.',
  bin_width_mismatch: 'The bins differ in width. Narrow bins were added up to match the wider ones.', range_mismatch: 'They cover different ranges. Only the shared part is compared.',
  receiver_mismatch: 'They came from different receivers.',
};
const onOff = (v) => (v ? 'on' : 'off');

export async function render({ rest: [id] }) {
  const o = await get(`/v1/observations/${id}`);
  const earlier = { profile_id: o.profile.id, to: o.started_at, limit: 30 };
  const scan = o.profile.spectrum_sweep && o.capture === 'scan' && o.spectrum_state === 'available';
  const [spectrum, by, before, changed, read, found] = await Promise.all([spectrumOf(o), origin(o), get('/v1/observations', earlier), scan ? changesOf(o.id).catch(() => null) : null, senders(o), highlightsOf(o.id)]);
  // Two recordings can be of different stations, so only sweeps are offered for comparison.
  const others = o.profile.spectrum_sweep ? before.observations.filter((b) => b.id !== o.id) : [];
  const name = o.profile.title || o.profile.id;
  const g = o.applied_gains;
  const manual = o.config_source === 'manual_override';
  let other = null;
  let picked = spectrum && notable(spectrum);

  const chart = spectrum && spectrumChart(() => ({
    spectrum, picked, lines: [other && { spectrum: other, levels: other.levels, kind: 'other' }, { levels: spectrum.levels, kind: 'latest' }].filter(Boolean),
  }), (p) => { if (!Number.isNaN(p.db)) { picked = p; chart.redraw(); } }, () => `Spectrum of ${name}`);
  const comparison = h('div', {});

  async function compare(baseline) {
    other = null;
    swap(comparison);
    if (baseline) {
      const b = others.find((x) => x.id === baseline);
      try {
        const [diff, base, found] = await Promise.all([get(`/v1/observations/${id}/diff`, { baseline_id: baseline }), spectrumOf(b), changesOf(id, baseline)]);
        other = base;
        swap(comparison, h('div', { 'data-testid': 'comparison', class: 'stack' }, h('hr'), h('h3', {}, `Compared with ${when(b.started_at, true)}`),
          diff.warnings.map((w) => note('', warnings[w] || w, 'warn', 'warn')), list(found, o.profile), h('details', {}, h('summary', {}, 'All differences'), differences(diff))));
      } catch (err) {
        swap(comparison, alarm(err instanceof Refused && err.code === 'spectrum_expired' ? 'Its spectrum is older than the station keeps.' : err.message));
      }
    }
    chart?.redraw();
  }

  const evidence = card({ class: '' }, h('header', {}, h('div', { class: 'actions' }, h('h2', {}, 'Measured evidence'), badge('', extent(o.profile)), manual && badge('warn', 'Manual override'), simulated() && badge('simulated', 'Simulated')), h('span', { class: 'mono dim' }, `${when(o.started_at, true)} ${zone()}`)),
    o.summary && h('div', { class: 'stats' }, h('div', {}, h('span', { class: 'soft' }, 'Strongest'), h('strong', { class: 'up' }, db(o.summary.peak_db))), h('div', {}, h('span', { class: 'soft' }, 'At'), h('strong', {}, `${megahertz(spectrum ? strongest(spectrum, 1)[0]?.hz || o.summary.peak_hz : o.summary.peak_hz)} MHz`)), h('div', {}, h('span', { class: 'soft' }, 'Background'), h('strong', {}, db(o.summary.median_db)))),
    h('hr'), chart || note('Spectrum no longer stored', 'The station keeps full spectra for a shorter time than this summary.'),
    chart && h('div', { class: 'under-chart' }, h('div', { class: 'keys' }, h('span', {}, h('i'), 'This reading'), h('span', {}, h('i', { class: 'other' }), 'Compared reading')), h('span', { class: 'dim small' }, 'Frequency (MHz)')),
    h('hr'), others.length ? select('Compare with', [['', 'Nothing'], ...others.map((b) => [b.id, `${when(b.started_at, true)}${b.capture === 'live' ? ' · live' : ''}${b.config_source === 'manual_override' ? ' · manual override' : ''}`])], '', compare) : h('p', { class: 'dim' }, o.profile.broadcast_audio || o.profile.broadcast_tv ? 'Recordings are not compared with each other.' : o.decoded ? 'Records of messages are not compared with each other.' : 'There is no earlier reading of this recipe to compare with.'), comparison);

  const agent = askPanel({ record: o.id });
  // show leads from a highlight to what it is about.
  const what = contents(o, read);
  const show = {
    signal: chart && ((hz) => { picked = snap(spectrum, hz); chart.redraw(); evidence.scrollIntoView({ block: 'start', behavior: 'smooth' }); }),
    sender: read && ((place) => {
      what.querySelectorAll('tr.marked').forEach((row) => row.classList.remove('marked'));
      const row = what.querySelector(`tr[data-place="${place}"]`);
      row?.classList.add('marked');
      row?.scrollIntoView({ block: 'center', behavior: 'smooth' });
    }),
    discuss: canAsk() && ((x) => agent.about({ observation_id: o.id, highlight_id: x.id }, `“${x.title}”`)),
  };

  const said = card({ class: 'agent', 'data-testid': 'interpretation' }, h('header', {}, h('h2', {}, 'Agent interpretation'), badge('agent', 'Not evidence')),
    h('p', { class: 'soft' }, 'No agent has commented on this observation. The station cannot store comments from agents yet. When it can, they will appear here, apart from the measurement and never mixed into it.'),
    h('hr'), h('div', { class: 'setting' }, h('span', { class: 'soft' }, 'You decide if a closer look is worth the receiver’s time.'), link(`#/plan?hz=${picked?.hz || o.summary?.peak_hz || ''}`, 'Plan follow-up')));

  const duty = nextDuty();
  const steps = [[o.started_at, 'Observation started'], [o.ended_at, `Measured for ${span(Date.parse(o.ended_at) - Date.parse(o.started_at))}`], [o.recorded_at, 'Saved on this station']];
  return {
    el: h('div', {}, page(`Records / ${o.id}`, name, button('Export JSON', () => save(o), { mark: 'down' }), link('#/records', 'All records', '', 'records')),
      h('div', { class: 'split' }, h('div', { class: 'stack' }, highlightsCard(found, o, show), agent.el, what, changesCard(changed, o.profile), evidence, said), h('div', { class: 'stack' },
        card({ 'data-testid': 'provenance' }, h('header', {}, h('h2', {}, 'Record details')), facts([
          ['Requested by', by?.name || 'Another caller', by?.kind === 'agent' ? 'data' : ''], by?.detail && [{ duty: 'Duty', agent: 'Run' }[by.kind] || 'Login', by.detail],
          ['Station', o.station_id], (several() || o.receiver_id !== 'main') && ['Radio', radioName(o.receiver_id)], ['Receiver', o.hardware_serial ? h('span', { class: 'mono' }, o.hardware_serial) : 'On another computer. Nobody could check which radio it was'], ['Recipe', o.profile.id], ['Settings', manual ? 'Manual override' : 'As in the recipe', manual ? 'warn' : ''],
          ['Kind', o.capture === 'live' ? 'Live view, until it was stopped' : o.profile.broadcast_audio ? 'Timed recording' : o.decoded ? 'Timed reading of messages' : 'Scan'], o.averaged_sweeps && ['Average of', plural(o.averaged_sweeps, 'sweep')], o.dropouts !== undefined && ['Lost samples', o.dropouts ? `${o.dropouts} times` : 'Never', o.dropouts ? 'warn' : ''],
          spectrum && ['Bins', `${plural(spectrum.levels.length, 'bin')} of ${hertz(spectrum.binHz)}`], ['Applied gain', gainWords(g)], ['Front-end amp', onOff(g.amp_enabled)], ['Antenna power', onOff(g.bias_tee_enabled)],
        ]), h('p', { class: 'dim small' }, `Applied means what the station set. ${g.tuner_gain_db === undefined ? 'A HackRF cannot report gains back.' : 'An RTL-SDR has one gain, and takes the closest step to that of the recipe.'} Levels are relative, not calibrated.`)),
        card({}, h('h2', {}, 'Timeline'), h('ul', { class: 'log' }, steps.map(([t, text]) => h('li', {}, h('span', { class: 'mono dim' }, clock(t, true)), h('div', {}, text))),
          duty && !state.station.hold && h('li', {}, h('span', { class: 'mono dim' }, clock(duty.next_due_at, true)), h('div', { class: 'soft' }, `Next: standing duty ${duty.id}`))))))),
    close: () => { player.release(); agent.close(); },
  };

  function differences(diff) {
    const base = other;
    const list = strongest(spectrum, 6).map((p) => {
      const at = Math.floor((p.hz - diff.start_hz) / diff.bin_width_hz);
      return { hz: p.hz, delta: diff.delta_db[at] };
    }).filter((d) => d.delta !== undefined);
    const all = diff.delta_db.map((v, i) => ({ v, hz: hzOf({ startHz: diff.start_hz, binHz: diff.bin_width_hz }, i) })).filter((d) => d.v !== null);
    const most = all.reduce((a, b) => (Math.abs(b.v) > Math.abs(a.v) ? b : a), { v: 0, hz: 0 });
    return [h('p', { class: 'soft' }, most.hz ? `Largest difference: ${change(most.v)} at ${megahertz(most.hz)} MHz. Positive means that this reading is stronger.` : 'No difference.'), !base && h('p', { class: 'dim small' }, 'The other spectrum cannot be drawn.'),
      table(['Signal', 'Difference'], list.map((d) => h('tr', {}, h('td', {}, `${megahertz(d.hz)} MHz`), h('td', { class: 'mono' }, d.delta === null ? 'no data' : change(d.delta)))))];
  }
}

async function save(o) {
  let spectrum = null;
  const read = await senders(o).catch(() => null);
  if (o.spectrum_state === 'available') spectrum = await get(`/v1/observations/${o.id}/spectrum`).catch(() => null);
  const url = URL.createObjectURL(new Blob([JSON.stringify({ observation: o, spectrum, ...(read && { [o.decoded.kind]: read }) }, null, 2)], { type: 'application/json' }));
  h('a', { href: url, download: `${o.id}.json` }).click();
  setTimeout(() => URL.revokeObjectURL(url), 10_000);
}
