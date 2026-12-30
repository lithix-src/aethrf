// The card “Other people” of the map: whom an owner may ask where they are, and what they share.
import { h, region, ticking } from '../lib/dom.js';
import { clock, span, when } from '../lib/format.js';
import { add, canPick, endLink, loadPeople, long, makeLink, message, others, pick, plain, removePerson, texting } from '../lib/others.js';
import { isOwner, now } from '../lib/store.js';
import { far, fromUs, us } from '../lib/us.js';
import { alarm, button, card, confirm, copy, select } from './fields.js';

const AGAIN = 15_000;
const FROM = 'aetherrf.from';
const ago = (at) => ticking(() => `${span(now() - Date.parse(at))} ago`);

// sharers are the markers of those who share where they are.
export const sharers = () => others.people.filter((p) => p.place).map((p) => ({ key: `them:${p.id}`, kind: 'them', shape: 'us', lat: p.place.latitude, lon: p.place.longitude, name: p.name, fresh: now() - Date.parse(p.place.shared_at) < 300_000, reach: p.place.accuracy_m, label: `${p.name}, within ${far(p.place.accuracy_m)}, shared at ${when(p.place.shared_at, true)}` }));

export function someone(key) {
  const p = others.people.find((one) => `them:${one.id}` === key);
  return p?.place && [h('h2', {}, p.name), h('p', { class: 'soft' }, 'Was here ', ago(p.place.shared_at), `, within ${far(p.place.accuracy_m)}. The map does not guess where they went.`),
    fromUs(p.place) && h('p', {}, 'That is ', h('strong', {}, fromUs(p.place)), ' of us.')];
}

// sending is the dialog from a name to a message on this phone.
function sending(p, done) {
  let minutes = '60';
  const field = h('input', { type: 'text', required: true, maxlength: 60, value: localStorage.getItem(FROM) || '' });
  const wrong = h('div', {});
  const body = h('div', { class: 'stack' });
  const box = h('dialog', { 'aria-label': `Ask ${p.name}`, onclose: () => { box.remove(); done(); } }, body);
  const make = async (event) => {
    event.preventDefault();
    const from = field.value.trim();
    if (!from) return;
    localStorage.setItem(FROM, from);
    try {
      const { url, stale_at: stale } = await makeLink(p.id, from, Number(minutes));
      const text = message(from, minutes, url);
      body.replaceChildren(h('h2', {}, `Send it to ${p.name}`),
        h('p', { class: 'soft' }, `The station sends nothing by itself. The link works for the first phone that agrees, until ${when(stale)}, and is shown only now.`),
        h('p', { class: 'code', 'data-testid': 'link' }, text),
        h('div', { class: 'actions' }, h('a', { class: 'button primary', href: texting(p.number, text) }, 'Text it'),
          navigator.share && button('Share', () => navigator.share({ text }).catch(() => {})), copy(() => text), button('Done', () => box.close())));
    } catch (err) { wrong.replaceChildren(alarm(err.message)); }
  };
  body.append(h('form', { onsubmit: make }, h('h2', {}, `Ask ${p.name} where they are`),
    h('p', { class: 'soft' }, 'They open a link on their own phone, read who asks, and say yes or no. They can stop at any time.'),
    h('label', { class: 'field' }, h('span', {}, 'Your name, which they will see'), field),
    select('For how long', long, minutes, (m) => { minutes = m; }), wrong,
    h('div', { class: 'actions' }, button('Cancel', () => box.close()), h('button', { class: 'button primary' }, 'Make the link'))));
  document.body.append(box);
  box.showModal();
}

// otherPeople needs what shows one of them on the map, and is told when something changed.
export function otherPeople(show, changed) {
  let wrong = '';
  let asked = 0;
  let closed = false;
  let adding = false;
  async function look() {
    asked = Date.now();
    try { await loadPeople(); wrong = ''; } catch (err) { wrong = err.message; }
    if (!closed) draw();
  }
  const does = (f) => async () => { try { await f(); await look(); } catch (err) { wrong = err.message; draw(); } };

  const state = (p) => (p.place ? ['Was there ', ago(p.place.shared_at), fromUs(p.place) && `, ${fromUs(p.place)}`, `. Shares until ${clock(p.ends_at)}`]
    : p.state === 'sharing' ? `Agreed, and no place yet. Until ${clock(p.ends_at)}` : p.state === 'asked' ? `Has a link and did not answer yet. It works until ${when(p.ends_at)}` : 'Shares nothing');
  const list = region({ class: 'stack' }, () => [others, us.place, isOwner()], () => [
    others.people.length > 0 && h('ul', { class: 'list people', 'data-testid': 'people' }, others.people.map((p) => h('li', {},
      p.place ? h('button', { type: 'button', class: 'plain', onclick: () => show(p) }, h('strong', {}, p.name), h('span', { class: 'soft small' }, state(p))) : h('div', {}, h('strong', {}, p.name), h('div', { class: 'soft small' }, state(p))),
      isOwner() && h('div', { class: 'actions' },
        others.door !== 'none' && button(p.state === 'not_asked' ? 'Ask' : 'New link', () => sending(p, look), { 'aria-label': `Ask ${p.name}` }),
        p.state !== 'not_asked' && button('End', does(() => endLink(p.id)), { 'aria-label': `End the link of ${p.name}` }),
        button('Remove', async () => { if (await confirm(`Remove ${p.name}?`, 'Their number, their link and where they are go from the station.', 'Remove')) await does(() => removePerson(p.id))(); }, { 'aria-label': `Remove ${p.name}` }))))),
    !others.people.length && h('p', { class: 'soft' }, 'Nobody yet. A phone number does not say where a phone is. You send someone a link, and they share it from their own phone if they agree.'),
    isOwner() && others.door === 'none' && h('p', { class: 'soft small', 'data-testid': 'no-door' }, 'Links need a public address for their one page first. On the computer of the station run ', h('code', {}, 'task phone:links'), '.')]);

  const name = h('input', { type: 'text', required: true, maxlength: 60, autocomplete: 'off' });
  const number = h('input', { type: 'tel', maxlength: 30, autocomplete: 'off' });
  const typed = h('form', { class: 'stack', hidden: true, onsubmit: async (e) => {
    e.preventDefault();
    if (number.value.trim() && !plain(number.value)) { wrong = 'That is not a phone number. It is optional.'; draw(); return; }
    await does(async () => { await add(name.value.trim(), plain(number.value)); [name.value, number.value, adding] = ['', '', false]; })();
  } }, h('label', { class: 'field' }, h('span', {}, 'Name'), name), h('label', { class: 'field' }, h('span', {}, 'Phone number, if you want to text it'), number),
  h('div', { class: 'actions' }, h('button', { class: 'button primary' }, 'Add'), button('Cancel', () => { adding = false; draw(); })));
  const more = region({ class: 'stack' }, () => [adding, isOwner()], () => isOwner() && !adding && [h('div', { class: 'actions' },
    canPick() && button('Pick from contacts', does(async () => { for (const one of await pick()) await add(one.name, one.number); }), { mark: 'plus' }),
    button(canPick() ? 'Type one' : 'Add someone', () => { adding = true; draw(); name.focus(); }, { mark: canPick() ? '' : 'plus' })),
  h('p', { class: 'dim small' }, canPick() ? 'Only those you pick reach the station, never the rest of your contacts.' : 'This browser cannot open your contacts, so type the name. Then share the link from your messages.')]);
  const trouble = region({}, () => [wrong], () => wrong && alarm(wrong));

  const el = card({ is: ['station', 'Them'], 'data-testid': 'others' }, h('h2', {}, 'Other people'), list, trouble, typed, more);
  function draw() {
    if (closed) return;
    [list, trouble, more].forEach((r) => r.update());
    typed.hidden = !adding;
    el.hidden = !isOwner() && !others.people.length;
    changed();
  }
  look();
  return {
    el,
    update() { [list, trouble, more].forEach((r) => r.update()); if (Date.now() - asked > AGAIN) look(); },
    close() { closed = true; },
  };
}
