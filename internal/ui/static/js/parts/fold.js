// Where the chat of the first page is: open at the top of the page, or folded away to a bar at the bottom, which
// leaves its room to the panels. The bar opens over the page for one question, and closes again. This browser
// remembers which of the two someone chose.
import { button } from './fields.js';

const KEY = 'aetherrf.chat';
const folded = () => localStorage.getItem(KEY) === 'folded';

export function folding(el) {
  const root = document.documentElement.style;
  const toChat = button('Back to the chat', () => { el.scrollIntoView({ block: 'start', behavior: 'smooth' }); el.querySelector('textarea')?.focus({ preventScroll: true }); }, { tone: 'primary to-chat', mark: 'agent' });
  toChat.hidden = true;
  // The page ends above the closed bar, however high it is.
  const size = new ResizeObserver(() => {
    if (!el.hasAttribute('data-folded')) root.removeProperty('--dock');
    else if (!el.hasAttribute('data-open')) root.setProperty('--dock', `${el.offsetHeight}px`);
  });
  // Far down the page a button leads back to an open chat.
  let far = false;
  const show = () => { toChat.hidden = !far || el.hasAttribute('data-folded') || !el.querySelector('.ask'); };
  const sight = new IntersectionObserver(([one]) => { far = !one.isIntersecting && one.boundingClientRect.bottom < innerHeight / 2; show(); });

  const open = (on = true) => el.toggleAttribute('data-open', on && el.hasAttribute('data-folded'));
  const blur = () => { if (el.contains(document.activeElement)) document.activeElement.blur(); };
  function fold(on) {
    localStorage.setItem(KEY, on ? 'folded' : 'open');
    place();
    if (on) blur(); else el.scrollIntoView({ block: 'start' });
  }
  function place() {
    el.toggleAttribute('data-folded', folded());
    el.removeAttribute('data-open');
    show();
  }
  place();
  size.observe(el);
  sight.observe(el);
  document.body.append(toChat);
  el.addEventListener('keydown', (e) => { if (e.key === 'Escape' && el.hasAttribute('data-open')) { open(false); blur(); } });
  return {
    open,
    // reach brings the chat into sight, for a button elsewhere on the page.
    reach: () => { if (el.hasAttribute('data-folded')) open(); else el.scrollIntoView({ block: 'nearest' }); },
    buttons: () => [
      button('Fold away', () => fold(true), { tone: 'small folds-away', 'aria-label': 'Fold the chat away' }),
      button('Keep it on the page', () => fold(false), { tone: 'small keeps' }),
      button('Close', () => { open(false); blur(); }, { tone: 'small folds', 'aria-label': 'Close the chat' })],
    close() { size.disconnect(); sight.disconnect(); toChat.remove(); root.removeProperty('--dock'); },
  };
}
