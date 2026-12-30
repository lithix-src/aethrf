// The card Receiver of the first page. It is the part that no agent can move or hide: the radio, what
// plays, the voice of the station, and whether the local agent may start scans.
import { h, region, ticking } from '../lib/dom.js';
import { fault } from '../lib/faults.js';
import { every, hertz, span, tail, when } from '../lib/format.js';
import { going, live, watch } from '../lib/live.js';
import { titled, televised } from '../lib/nowplaying.js';
import { allow, allowed, onAllow } from '../lib/operate.js';
import { several } from '../lib/radios.js';
import { speaker } from '../lib/sound.js';
import { activeDuties, mayScan, now, simulated, state, title, waiting, working } from '../lib/store.js';
import { canAsk } from './ask.js';
import { badge, card, facts, toggle } from './fields.js';
import { radioField, radioList } from './radios.js';
import { voiceState } from './voice.js';

// what this page plays, or watches live.
function playing() {
  if (!going()) return ['Nothing', ''];
  const { status } = live;
  if (status?.television) return [televised(status.television) || `Channel at ${hertz(status.television.frequency_hz)}`, 'live'];
  if (status?.frequency_hz && !status.pictures) return [`${[...new Set([titled(status.frequency_hz, status.station_text), hertz(status.frequency_hz)])].join(', ')}`, speaker.playing() ? 'live' : 'live, sound off'];
  return [title(live.job?.profile_id) || 'Live view', 'live, no sound'];
}

// rail shows `recipe()` and the time of its latest reading, `last()`. chosen() is called when someone chose a radio.
export function rail({ recipe, last, chosen }) {
  const duty = () => activeDuties().find((d) => d.profile_id === recipe()?.id);
  const about = region({}, () => [several() ? state.radios : state.station.receiver, state.station.hold, duty(), waiting().length], () => {
    const rx = state.station.receiver;
    const mine = duty();
    const tone = state.station.hold ? ['bad', 'Held'] : !working() ? ['warn', fault(rx.reason).title] : rx.active_job_id ? ['data', 'Scanning'] : rx.state === 'unknown' ? ['', 'Not used yet'] : ['good', 'Monitoring'];
    const one = !several();
    return [h('header', {}, h('h2', {}, one ? 'Receiver' : 'Receivers'), one && badge(...tone)), radioList(), facts([
      one && ['Device', simulated() ? 'Simulated' : 'HackRF One'], ...(simulated() || !one ? [] : [['Serial ending', tail(rx.hardware_serial || rx.expected_serial)]]),
      ['Standing duty', mine ? mine.id : 'None'], mine && ['Sweeps', every(mine.cadence_seconds)],
      ['Last reading', last() ? ticking(() => `${span(now() - last())} ago`) : 'None yet', mine?.freshness === 'stale' ? 'warn' : ''],
      mine && ['Next sweep', when(mine.next_due_at, true)],
    ])];
  });
  const plays = region({ 'data-testid': 'playing' }, playing, () => { const [what, how] = playing(); return facts([['Playing', how ? `${what}, ${how}` : what]]); });
  const talking = voiceState();
  const voice = h('div', { 'data-testid': 'voice' }, talking.el); // Empty until the station can listen and speak.
  const lever = mayScan() && canAsk() && toggle('The local agent may start scans', allowed(), allow);
  const off = [watch((what) => { if (what === 'state') plays.update(); }), onAllow((on) => { if (lever) lever.querySelector('[role="switch"]').setAttribute('aria-checked', String(on)); })];
  const el = card({ is: 'station', 'data-testid': 'rail' }, about, plays, voice, lever,
    several() && [h('hr'), radioField(chosen), h('p', { class: 'dim small' }, 'The charts show this radio, or the main one. Buttons on this page use it too.')]);
  return { el, update() { about.update(); plays.update(); }, close() { off.forEach((f) => f()); talking.close(); } };
}
