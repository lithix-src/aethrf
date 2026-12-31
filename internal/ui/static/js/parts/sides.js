// The two columns at the sides of a wide window, which someone can fold away: the menu to a strip of icons, on every
// page, and what is here now on the first page to a strip that says how much is new. This browser remembers both.
// In a narrower window the menu is a button, and what is here now stands below the chat, so neither is folded there.
import { h, icon, region } from '../lib/dom.js';
import { fresh } from '../lib/fresh.js';
import { button } from './fields.js';

const kept = (key) => ({ on: () => localStorage.getItem(key) === 'folded', set: (on) => localStorage.setItem(key, on ? 'folded' : 'open') });
const menu = kept('aetherrf.menu');
const side = kept('aetherrf.side');

// menuFold returns the button that folds the menu in `top`. The words stay, for whoever reads with a screen reader,
// and are shown when the pointer rests on an icon.
export function menuFold(top) {
  const el = h('button', { type: 'button', class: 'menu-fold', 'aria-controls': 'screens', onclick: () => { menu.set(!menu.on()); place(); } });
  function place() {
    const on = menu.on();
    document.body.toggleAttribute('data-menu-folded', on);
    el.replaceChildren(icon(on ? 'unfold' : 'fold'));
    el.setAttribute('aria-expanded', String(!on));
    el.setAttribute('aria-label', on ? 'Show the whole menu' : 'Fold the menu to icons');
    el.title = el.getAttribute('aria-label');
    for (const one of top.querySelectorAll('.screens :is(a, button), :scope > .button')) one.title = on ? one.textContent : '';
  }
  place();
  top.querySelector('.brand').after(el);
}

// sideFold adds to `el`, the column beside the chat, the button that folds it away and the strip that brings it back.
export function sideFold(el) {
  const fold = button('Fold away', () => turn(true), { tone: 'small side-fold', 'aria-label': 'Fold what is here now away' });
  const strip = region({ class: 'side-strip' }, () => [fresh.now?.news.length], () => {
    const news = fresh.now?.news.length || 0;
    return h('button', { type: 'button', title: 'Show what is here now', 'aria-label': `Show what is here now${news ? `, ${news} new` : ''}`, onclick: () => turn(false) },
      icon('fold'), news > 0 && h('b', {}, String(news)), h('span', {}, 'Here now'));
  });
  const place = () => el.toggleAttribute('data-folded', side.on());
  function turn(on) {
    side.set(on);
    place();
    (on ? strip.querySelector('button') : fold).focus({ preventScroll: true });
  }
  place();
  el.prepend(fold, strip);
  return { update: strip.update };
}
