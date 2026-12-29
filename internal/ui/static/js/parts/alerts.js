// What NOAA weather radio sent as text: warnings, and the tests that come every week. A test must
// never look like a warning, and none must never look like “all is well”.
import { h } from '../lib/dom.js';
import { when } from '../lib/format.js';
import { badge } from './fields.js';

const MANY = 6;
const TONES = { warning: 'bad', emergency: 'bad', watch: 'warn', statement: 'data', message: '', test: '' };
const WORDS = { warning: 'Warning', emergency: 'Emergency', watch: 'Watch: it may come', statement: 'Statement', message: 'For the people who run it', test: 'Test' };

const list = (areas) => areas.map((a) => a.title).join('; ');

function one(a) {
  const past = Date.parse(a.until) < Date.now();
  return h('li', { 'data-testid': 'alert', 'data-kind': a.kind }, h('div', { class: 'stack' },
    h('div', { class: 'actions tags' }, h('strong', {}, a.title), badge(TONES[a.kind], WORDS[a.kind]), past && badge('', 'Time is over')),
    a.kind === 'test' && h('p', { class: 'small' }, 'Nothing is happening. The system is only being tried.'),
    h('p', { class: 'small' }, list(a.areas.slice(0, MANY))),
    a.areas.length > MANY && h('details', {}, h('summary', {}, `${a.areas.length - MANY} more areas`), h('p', { class: 'small' }, list(a.areas.slice(MANY)))),
    h('p', { class: 'dim small' }, `Issued ${when(a.issued_at)}, until ${when(a.until)}. From ${a.sender || a.sent_by}, sent by ${a.station}.`),
    !a.confirmed && h('p', { class: 'small' }, a.copies === 1 ? 'Heard only once, so a county or a time can be wrong.' : 'Its copies differ, so a county or a time can be wrong.')));
}

// alerts shows the newest first. Nothing is shown if nobody listened for any.
export function alerts(all, { live = false } = {}) {
  if (!all) return null;
  return h('div', { class: 'stack', 'data-testid': 'alerts' }, h('span', { class: 'label' }, 'Warnings as text'),
    all.length ? h('ul', { class: 'list' }, all.toReversed().map(one))
      : h('p', { class: 'dim small' }, live ? 'No warning or test was sent since you started to listen. One that was sent before is not here.' : 'No warning or test was sent while someone listened. That does not mean that there was none.'),
    h('p', { class: 'dim small' }, 'Only what is sent while the station listens is seen. This is not a substitute for a weather radio with an alarm.'));
}
