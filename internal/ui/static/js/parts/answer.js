// One question and its answer: the text with its sources, what it cost, and the scans that
// the model proposes or, if someone allowed it, started. Nothing here is evidence, and nothing starts by itself.
import { h, region, swap } from '../lib/dom.js';
import { get } from '../lib/api.js';
import { megahertz, when } from '../lib/format.js';
import { describe, intention } from '../lib/scan.js';
import { isOwner, mayScan } from '../lib/store.js';
import { alarm, button, link, note } from './fields.js';
import { ownCall } from './owncall.js';
import { given } from './memory.js';
import { keeper } from './interpretations.js';

// The page has a link instead of these words of the station.
const where = ' An owner can change this under Settings, Limits.';
const count = (n) => n.toLocaleString('en-US');

// away leads out of the station, on a click.
const away = (url, text) => h('a', { href: url, target: '_blank', rel: 'noopener noreferrer' }, text);

// target is where the data of a source can be opened on the page.
function target(s) {
  const a = s.arguments;
  if (s.outside) return away(s.outside.url, 'Search there yourself');
  if (s.tool === 'aetherrf_read_surroundings') return link(`#/map${a.name ? `?near=${encodeURIComponent(a.name)}` : ''}`, 'Show it on the map');
  if (a.observation_id) return link(`#/record/${a.observation_id}`, 'Open the record');
  if (a.frequency_hz) return link(`#/find?q=${megahertz(a.frequency_hz)}`, `About ${megahertz(a.frequency_hz)} MHz`);
  return null;
}

// visual is what the visuals of the page can show of a source. The station says it, or the
// model's own request to the station does.
function visual(s) {
  if (s.shows) return s.shows;
  const { observation_id, profile_id, frequency_hz } = s.arguments || {};
  return (observation_id || profile_id || frequency_hz) && { observation_id, profile_id, frequency_hz };
}
const toVisuals = (look, show) => look && show && button('Show on the page', () => show(look), { tone: 'small' });

// showSource opens exactly what the model got.
async function showSource(id, s) {
  const text = h('div', {}, h('p', { class: 'soft' }, 'Loading'));
  const box = h('dialog', { class: 'reading', 'aria-label': `Source ${s.number}`, onclose: () => box.remove() }, h('h2', {}, `[${s.number}] ${s.title}`),
    s.outside && note('From the internet', `${s.outside.title} was searched for “${s.arguments.query}”. The station measured none of this, and nobody checked it.`),
    s.tool_server && note('From a tool of your own', `${s.tool_server.title} answered this. The station measured none of it, and did not check it.`),
    h('p', { class: 'soft small' }, `The station gave the model this ${when(s.at, true)}.${s.shortened ? ' It was longer, and the model got only the beginning.' : ''}`), text,
    h('div', { class: 'actions' }, target(s), button('Close', () => box.close())));
  box.addEventListener('click', (e) => e.target.closest('a') && box.close());
  document.body.append(box);
  box.showModal();
  try {
    const got = (await get(`/v1/discussions/${id}/sources/${s.number}`)).text;
    swap(text, h('pre', { class: 'given', tabindex: '0' }, pretty(got)));
  } catch (err) { swap(text, alarm(err.message)); }
}

function pretty(text) {
  try { return JSON.stringify(JSON.parse(text), null, 2); } catch { return text; }
}

const afar = (s) => s.outside || s.tool_server;

const pieces = {
  source: (p, d) => {
    const s = d.sources[p.source - 1];
    return h('button', { type: 'button', class: `cite${afar(s) ? ' outside' : ''}`, 'aria-label': `Source ${p.source}${s.outside ? ', from the internet' : s.tool_server ? ', from a tool of your own' : ''}`, onclick: () => showSource(d.id, s) }, p.text);
  },
  unknown_source: (p) => h('del', { title: 'There is no such source' }, p.text),
  not_found: (p) => h('mark', { title: 'This figure is in none of the sources' }, p.text),
};

function cost(t) {
  if (!t.tokens) return t.state === 'answering' ? null : 'The server does not say how many tokens it used.';
  const { in: read, out: wrote, used, context } = t.tokens;
  const full = context ? `. Its context is ${Math.min(100, Math.round((100 * used) / context))}% full: ${count(used)} of ${count(context)}` : `. How full its context is, a test in Settings, Models finds out`;
  return `Read ${count(read)} tokens and wrote ${count(wrote)}${full}.`;
}

const crowded = (t) => t.tokens?.context && t.tokens.used >= 0.8 * t.tokens.context;

function proposal(p) {
  const scan = intention();
  const outcome = h('div', { role: 'status', class: 'small' });
  const start = button('Start this scan', () => {
    start.disabled = true;
    scan.run({ profile_id: p.profile_id, start_within_seconds: 600, ...(p.range && { range: p.range }) }, (step) => {
      start.disabled = !['refused', 'unsure'].includes(step.phase) && !step.over;
      swap(outcome, h('span', {}, step.text, ' '), step.job?.observation_id && h('a', { href: `#/record/${step.job.observation_id}` }, 'Open the record'));
    });
  }, { mark: 'plus' });
  return h('li', { 'data-testid': 'proposal' }, h('div', {}, h('strong', {}, `It proposes a scan: ${p.title}`), h('div', { class: 'soft' }, p.why), outcome),
    p.may_start && mayScan() ? start : h('span', { class: 'dim small' }, 'Your login may not start it'));
}

const outcomes = { found: 'Found something', nothing: 'Found nothing', failed: 'Did not work' };
const search = (x) => h('li', { 'data-testid': 'search' }, h('div', {}, h('strong', {}, `It searched ${x.title} for “${x.query}”`),
  h('div', { class: 'soft small' }, `${outcomes[x.state]}${x.source ? `: source ${x.source}` : ''}. ${x.detail || ''}`)), away(x.url, 'Search there yourself'));

const started = (x) => h('li', { 'data-testid': 'started-scan' }, h('div', {}, h('strong', {}, `It scanned: ${x.title}`), h('div', { class: 'soft' }, x.why)),
  x.observation_id ? link(`#/record/${x.observation_id}`, 'Open the record') : h('span', { class: 'soft small' }, describe(x).text));

const failed = (t) => {
  if (t.state !== 'failed' && t.state !== 'stopped') return null;
  const title = t.state === 'failed' ? 'No answer' : t.reason === 'stop_requested' ? 'Stopped' : 'The answer was interrupted';
  return note(title, [t.detail, t.advice].filter(Boolean).join(' '), 'warn', 'warn');
};

// basis says where the answer comes from. The station knows it, whatever the model writes.
const basis = {
  live: (l) => `From the live view, as it was at ${when(l.at, true)}.`,
  scan: (l) => `From a new scan for this question, at ${when(l.at, true)}. ${l.detail || ''}`,
  records: (l) => `From older records, without a new look. ${l.detail}`,
};

// done offers what the page can do for the answer, or did. A click does it again.
const done = (a, act) => h('div', { class: 'actions', 'data-testid': 'action' }, a.action === 'open' ? link(a.page, a.title, 'primary', 'arrow')
  : a.action === 'stop' ? h('span', { class: 'soft small' }, 'Stopped on this page.')
    : [button(a.title, () => act(a), { tone: a.starts ? '' : 'primary', mark: a.player ? 'sound' : 'live' }), a.action === 'refresh' ? h('span', { class: 'soft small' }, a.starts ? 'Started. “Here now” shows how far it is.' : 'Takes about 3 minutes. “Here now” shows how far it is.')
      : a.starts ? h('span', { class: 'soft small' }, 'Opened here.') : a.uses_receiver && h('span', { class: 'soft small' }, 'Uses the receiver until you stop.')]);

// words are the question and its answer. say speaks an answer, and is absent if the station cannot.
const words = (d, t, { act, say }) => [h('p', { class: 'asked' }, t.question),
  t.parts.length > 0 && h('p', { class: 'said', 'data-testid': 'answer' }, t.parts.map((p) => (pieces[p.kind] ? pieces[p.kind](p, d) : p.text))),
  t.say && say && h('div', { class: 'actions' }, button('Hear it', () => say(d.id, d.turns.indexOf(t) + 1, t.say), { tone: 'small', mark: 'sound' })),
  failed(t),
  t.action && (act || t.action.action === 'open') && done(t.action, act)];

// rest is what there is to know about an answer, and what follows from it. record is the one that the page is about,
// if it is, and kept is called when an answer was kept. sent gets the discussion after a call was sent, and goOn asks
// another question.
function rest(d, t, { record, kept, sent, goOn }) {
  const has = (kind) => t.parts.some((p) => p.kind === kind);
  const over = t.state !== 'answering';
  return [t.limits_reached && h('div', { 'data-testid': 'limits-reached' }, note(t.limits_reached.length === 1 ? 'It met a limit' : 'It met some limits', [...t.limits_reached.map((l) => l.detail.replace(where, '')), isOwner() ? h('a', { href: '#/settings/limits' }, 'Change the limits') : 'The owner of the station can change this.'].flatMap((x) => [x, ' ']), '', 'info')),
    t.cut && !t.limits_reached && note('', 'The answer reached its limit and ends too early. Ask for the rest, or for a shorter one.', 'warn', 'warn'),
    has('not_found') && h('p', { class: 'small soft' }, 'A marked figure is in none of the sources. The model worked it out, knows it from elsewhere or made it up.'),
    has('unknown_source') && h('p', { class: 'small soft' }, 'A crossed-out number leads nowhere: there is no such source.'),
    t.parts.some((p) => p.kind === 'source' && d.sources[p.source - 1].outside) && h('p', { class: 'small soft', 'data-testid': 'from-outside' }, h('span', { class: 'cite outside' }, '[ ]'), ' marks what comes from the internet. This station did not measure it.'),
    t.parts.some((p) => p.kind === 'source' && d.sources[p.source - 1].tool_server) && h('p', { class: 'small soft', 'data-testid': 'from-own' }, h('span', { class: 'cite outside' }, '[ ]'), ' marks what comes from a tool of your own. This station did not measure it.'),
    t.calls?.length > 0 && h('ul', { class: 'list' }, t.calls.map((c) => ownCall(d, c, { sent, goOn }))),
    t.searches?.length > 0 && h('ul', { class: 'list' }, t.searches.map(search)),
    t.looked && h('p', { class: 'soft small', 'data-testid': 'looked' }, basis[t.looked.from](t.looked)),
    t.operate && !t.looked && !t.action && t.state === 'answered' && !t.scans?.length && h('p', { class: 'soft small', 'data-testid': 'no-scan' }, 'It started no scan for this answer, whatever it says.'),
    t.scans?.length > 0 && h('ul', { class: 'list' }, t.scans.map(started)),
    t.proposals.length > 0 && h('ul', { class: 'list' }, t.proposals.map(proposal)),
    over && !t.looked_up && t.parts.length > 0 && h('p', { class: 'small soft' }, 'This model cannot look things up. It knew only what it was given at the start, so ask about one record or choose a model that uses tools.'),
    over && crowded(t) && note('', 'The model’s memory for this discussion is nearly full. Start a new one, or give the model more context.', 'warn', 'warn'),
    over && given(t.memory),
    keeper(d, t, { record, kept }),
    over && h('p', { class: 'dim small' }, t.by_station ? `Answered by the station itself, ${when(t.asked_at, true)}. The model was not asked.` : `${t.model}, ${when(t.asked_at, true)}. ${cost(t)}`)];
}

// turnBox is one question of the discussion. about() returns it with what the page can do, and `frame` is the place for
// what the agent shows, between the words and the rest. Only what has changed is drawn again.
export function turnBox(about, frame) {
  const depends = () => { const { d, t, say } = about(); return [t, d.sources.length, Boolean(say)]; };
  const parts = [words, rest].map((draw) => region({ class: 'parts' }, depends, () => { const { d, t, ...can } = about(); return draw(d, t, can); }));
  const el = h('article', { class: 'turn', 'data-testid': 'turn' }, parts[0], frame, parts[1]);
  el.update = () => { el.dataset.state = about().t.state; parts.forEach((r) => r.update()); };
  el.update();
  return el;
}

// sources lists what the station gave the model.
export const sources = (d, show) => d.sources.length > 0 && h('details', { 'data-testid': 'sources' }, h('summary', {}, `What the model was given: ${d.sources.length} ${d.sources.length === 1 ? 'source' : 'sources'}`),
  h('ul', { class: 'list' }, d.sources.map((s) => h('li', {}, h('div', {}, h('strong', {}, `[${s.number}] ${s.title}`), afar(s) && h('span', { class: 'soft small' }, s.outside ? ' From the internet' : ' From a tool of your own'), h('code', { class: 'source' }, `${s.tool} ${JSON.stringify(s.arguments)}`)),
    h('div', { class: 'actions' }, toVisuals(visual(s), show), button('Show it', () => showSource(d.id, s), { tone: 'small' }))))));
