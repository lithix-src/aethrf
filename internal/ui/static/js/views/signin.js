import { asset, h, swap } from '../lib/dom.js';
import { Refused, signIn, signOut } from '../lib/api.js';
import { license } from '../lib/source.js';
import { alarm } from '../parts/fields.js';

export function signInPage(enter, message) {
  const field = h('input', { type: 'password', autocomplete: 'off', required: true, spellcheck: 'false' });
  const keep = h('input', { type: 'checkbox', checked: true });
  const problem = h('div', {}, message && alarm(message));
  const submit = async (event) => {
    event.preventDefault();
    signIn(field.value, keep.checked);
    try {
      await enter();
    } catch (err) {
      signOut();
      swap(document.querySelector('.sign-in .problem'), alarm(err instanceof Refused && err.status === 401 ? 'The station does not accept this login.' : err.message));
    }
  };
  problem.className = 'problem';
  return h('main', { class: 'sign-in' }, h('div', { class: 'brand' }, h('img', { src: asset('icon.svg'), alt: '', width: 34, height: 34 }), 'AetherRF'),
    h('h1', {}, 'Sign in to this station'),
    h('p', {}, 'On the computer that runs the station, enter ', h('code', {}, 'task ui'), ' and open the link it prints. It signs you in as the owner. For a phone, enter ', h('code', {}, 'task phone:link'), ' and scan the code.'),
    h('form', { onsubmit: submit }, h('label', { class: 'field' }, h('span', {}, 'Login secret'), field),
      h('label', { class: 'check' }, keep, 'Keep me signed in on this device'), problem,
      h('button', { class: 'button primary' }, 'Sign in')), h('p', { class: 'small' }, license()));
}
