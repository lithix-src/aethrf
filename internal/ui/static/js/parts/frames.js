// What the local agent shows inside of the chat: under the words of an answer there is room for one visual, or for
// the player that an action opens. It stays there while the talk goes on. A visual comes from the records, and only
// an action uses the receiver.
import { h, icon, swap } from '../lib/dom.js';
import { button, note } from './fields.js';
import { carryOut } from './players.js';
import { best, visual, visualsFor } from './visual.js';

// frames keeps one frame for each answer, by its key. larger(look) puts a visual on the page, if the page has room.
export function frames({ larger }) {
  const all = new Map();
  let seen = null; // What was put here last, and when: { look, at }.
  let playing = ''; // The key of the player. There is one receiver, so there is one.

  function make(key) {
    const el = h('div', { class: 'framed', 'data-testid': 'in-chat', hidden: true });
    const one = { el, part: null, turn: 0, wanted: null };
    const shut = () => {
      one.turn++;
      one.part?.close();
      one.part = null;
      if (seen?.key === key) seen = null;
      if (playing === key) playing = '';
      el.removeAttribute('data-open');
      swap(el, one.wanted && h('div', { class: 'actions' }, button('Show it here', () => look(key, one.wanted), { tone: 'small', mark: 'picture' })));
      el.hidden = !one.wanted;
    };
    const fill = (part, now, ...more) => {
      one.part = part;
      el.hidden = false;
      el.dataset.open = '';
      swap(el, part.el, h('div', { class: 'actions' }, more, button('Close it', shut, { tone: 'small' })));
      seen = now && { key, look: now, at: Date.now() };
    };
    const fail = (title, text) => { shut(); el.hidden = false; swap(el, note(title, text, 'warn', 'info')); };
    all.set(key, Object.assign(one, { shut, fill, fail }));
    return one;
  }
  const at = (key) => all.get(key) || make(key);

  // look shows one of the station's visuals: one that it chose already, or the best for a record or a frequency.
  async function look(key, wanted) {
    const one = at(key);
    one.shut();
    one.wanted = wanted;
    const mine = ++one.turn;
    try {
      const found = wanted.page ? wanted : best(await visualsFor(wanted));
      if (mine !== one.turn) return;
      if (!found?.ready) { one.fail('Nothing to show', found?.missing || 'Nothing is recorded yet.'); return; }
      let now = found;
      const next = await visual(found, (other) => { now = other; seen = { key, look: other, at: Date.now() }; });
      if (mine !== one.turn) { next.close(); return; }
      one.fill(next, now, larger && button('Larger, on the page', () => larger(now), { tone: 'small', mark: 'expand' }));
    } catch (err) { if (mine === one.turn) one.fail('Nothing to show', err.message); }
  }

  // act carries out what the agent answered with, as if the person had pressed the button for it.
  async function act(key, action) {
    const one = at(key);
    const mine = ++one.turn;
    try {
      const next = await carryOut(action);
      if (!next) return;
      if (mine !== one.turn) { next.close(); return; }
      if (playing) all.get(playing)?.shut();
      one.shut();
      playing = key;
      one.fill({ ...next, el: h('div', { class: 'stack' }, h('p', { class: 'soft small opened', 'data-testid': 'opened' }, icon('agent'), action.title), next.el) }, null);
    } catch (err) { one.fail('Not opened', err.message); }
  }

  return {
    look, act,
    of: (key) => at(key).el,
    // offer has a button for what an earlier answer showed, and opens nothing.
    offer(key, wanted) { const one = at(key); if (one.wanted || one.part) return; one.wanted = wanted; one.shut(); },
    // now is what the person sees in the chat, if they chose nothing else after `since`.
    now(since) {
      if (!seen || seen.at < since) return {};
      const { visual: name, frequency_hz: hz, observation_id: id, kind } = seen.look;
      return { visual: name, ...(hz && { frequency_hz: hz }), ...(id && { observation_id: id }), ...(kind && { kind }) };
    },
    keep(keys) { for (const [key, one] of all) if (!keys.includes(key)) { one.wanted = null; one.shut(); all.delete(key); } },
    update() { for (const one of all.values()) one.part?.update(); },
    close() { for (const one of all.values()) { one.wanted = null; one.shut(); } all.clear(); },
  };
}
