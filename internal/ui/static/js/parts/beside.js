// What plays beside the main broadcast, and the buttons that add more. A radio takes in a piece of
// the spectrum, and every public broadcast in it can play at the same time.
import { h, region, swap } from '../lib/dom.js';
import { bandAt, channel, tvChannel } from '../lib/bands.js';
import { add, beside, hear, MOST, onBeside, others, receiving, stop, tunedTo } from '../lib/beside.js';
import { going, hearing, live, mayFinish, watching } from '../lib/live.js';
import { alarm, badge, button, card } from './fields.js';

const mhz = (hz) => Number((hz / 1e6).toFixed(3));
const named = (p) => [p.channel, p.name].filter(Boolean).join(' ') || `Program ${p.number}`;
const shown = (one) => one.status?.television?.programs.find((p) => p.shown);

function heading(one) {
  const hz = tunedTo(one);
  if (one.tube) return [shown(one) ? named(shown(one)) : `Channel ${tvChannel(hz)?.number}`, 'Picture without sound'];
  return [one.status?.station_text?.name || `${mhz(hz)} MHz`, `${mhz(hz)} MHz · ${bandAt(hz).title}`];
}

function state(one) {
  if (one.phase === 'ending') return badge('', 'Stopping');
  if (one.phase === 'lost') return badge('warn', 'Connection lost, trying again');
  if (one.phase === 'waiting') return badge('', 'Starting');
  const good = one.tube ? one.status?.television?.received : one.status?.station_heard;
  return good === undefined ? badge('', 'Looking for the station') : good ? badge('good', 'Received') : badge('warn', one.tube ? 'Nothing received' : 'Probably only static');
}

// small keeps its element for as long as its broadcast plays, so that the picture does not start anew.
const drawn = new WeakMap();
function small(one) {
  let el = drawn.get(one);
  if (el) return el;
  const text = region({}, () => [heading(one), one.phase, one.status?.station_heard, one.status?.television?.received], () => {
    const [title, below] = heading(one);
    return h('div', { class: 'setting' }, h('div', {}, h('strong', {}, title), h('p', { class: 'soft small' }, below)), state(one));
  });
  const what = one.tube ? 'Make it large' : 'Hear this one';
  const buttons = region({ class: 'actions' }, () => [one.phase, heading(one)[0]], () => [
    button(what, () => hear(one), { mark: one.tube ? 'expand' : 'sound', 'aria-label': `${what}: ${heading(one)[0]}` }),
    mayFinish(one.job) && button('Stop', () => stop(one), { mark: 'stop', disabled: one.phase === 'ending', 'aria-label': `Stop ${heading(one)[0]}` })]);
  el = h('li', { class: 'beside', 'data-testid': 'beside' }, one.tube && h('div', { class: 'screen-frame' }, one.tube.el), text, buttons);
  if (one.tube) one.tube.el.className = 'screen';
  el.update = () => { text.update(); buttons.update(); };
  drawn.set(one, el);
  return el;
}

// playBeside returns an element with update() and close(). stations are frequencies that a scan saw.
export function playBeside(stations) {
  const playing = () => [tunedTo(live), ...others().map(tunedTo)];
  const list = h('ul', { class: 'besides' });
  const words = region({}, () => [beside.problem, beside.ended], () => [beside.problem && alarm(beside.problem), beside.ended && h('p', { class: 'soft small', role: 'status' }, beside.ended)]);
  const near = () => { const r = receiving(); return r && !watching() ? stations.filter((hz) => hz >= r.from_hz && hz <= r.to_hz && !playing().includes(hz)) : []; };
  const watched = () => [shown(live), ...others().map(shown)].map((p) => p?.number);
  const programs = () => (watching() ? (live.status?.television?.programs || []).filter((p) => !p.encrypted && !watched().includes(p.number)) : []);
  const range = () => { const r = receiving(); return r && [r.from_hz, r.to_hz]; };

  const more = region({ class: 'stack' }, () => [live.phase, mayFinish(live.job || {}), range(), near(), programs(), beside.asking, others().length], () => {
    if (live.phase !== 'on' || !mayFinish(live.job) || !receiving()) return null;
    if (others().length >= MOST) return h('p', { class: 'dim small' }, `This page plays at most ${MOST + 1} at once. Stop one to add another.`);
    if (watching()) {
      return programs().length > 0 && [h('p', { class: 'label' }, 'Add another program of this channel'),
        h('div', { class: 'signals' }, programs().map((p) => h('button', { type: 'button', disabled: beside.asking, onclick: () => add(tunedTo(live), p.number) }, named(p))))];
    }
    const [from, to] = range();
    const field = h('input', { type: 'number', min: from / 1e6, max: to / 1e6, step: 'any', required: true, 'aria-label': 'Add a frequency in MHz' });
    return [h('p', { class: 'label' }, `Add a station between ${mhz(from)} and ${mhz(to)} MHz`),
      near().length > 0 && h('div', { class: 'signals' }, near().map((hz) => h('button', { type: 'button', disabled: beside.asking, onclick: () => add(hz) }, mhz(hz)))),
      h('form', { class: 'inline', onsubmit: (event) => { event.preventDefault(); const hz = Math.round(Number(field.value) * 1e6); add(channel(hz) || hz); } }, field, h('button', { class: 'button', disabled: beside.asking }, 'Add'))];
  });
  const whole = card({ 'data-testid': 'at-once' }, h('h2', {}, 'At the same time'),
    h('p', { class: 'soft small' }, 'The radio takes in more than one broadcast. Others near this one can play too, each with a record of its own. You hear one at a time.'), list, words, more);
  const el = region({}, () => going() && (hearing() || watching()), () => (going() && (hearing() || watching()) ? whole : null));
  const redraw = el.update;
  el.update = () => {
    redraw();
    const now = others().map(small);
    if (now.length !== list.children.length || now.some((one, i) => list.children[i] !== one)) {
      swap(list, now);
      for (const one of others()) one.tube?.on();
    }
    for (const part of [...now, words, more]) part.update();
  };
  el.close = onBeside(() => el.update());
  el.update();
  return el;
}
