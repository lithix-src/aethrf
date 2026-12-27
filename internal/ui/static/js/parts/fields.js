// Small pieces that every screen uses.
import { h, icon } from '../lib/dom.js';

export const page = (crumb, title, ...actions) => h('header', { class: 'page' },
  h('div', {}, h('p', { class: 'crumb' }, crumb), h('h1', {}, title)), h('div', { class: 'actions' }, actions));

export const card = (props, ...children) => h('section', { ...props, class: `card ${props?.class || ''}` }, children);
export const badge = (tone, text) => h('span', { class: `badge ${tone}` }, text);
export const link = (href, text, tone = '', mark) => h('a', { class: `button ${tone}`, href }, mark && icon(mark), text);
export const button = (text, onclick, { tone = '', mark, ...props } = {}) => h('button', { type: 'button', class: `button ${tone}`, onclick, ...props }, mark && icon(mark), text);
// copy is a button that copies text, or says how if the browser refuses.
export const copy = (text) => button('Copy', (e) => navigator.clipboard.writeText(text()).then(() => { e.target.textContent = 'Copied'; }, () => { e.target.textContent = 'Select the text to copy it'; }));
export const note = (title, text, tone = '', mark = 'info') => h('div', { class: `note ${tone}` }, icon(mark), h('div', {}, title && h('strong', {}, title), h('p', {}, text)));

export const facts = (rows, props) => h('dl', { class: 'facts', ...props }, rows.filter(Boolean).map(([name, value, tone]) => h('div', {}, h('dt', {}, name), h('dd', { class: tone || '' }, value))));

export function toggle(label, on, change, { hidden = false, ...props } = {}) {
  const el = h('button', { type: 'button', role: 'switch', class: 'switch', 'aria-checked': String(on), 'aria-label': label, onclick: () => change(el.getAttribute('aria-checked') !== 'true'), ...props }, h('span', {}));
  return hidden ? el : h('div', { class: 'setting' }, h('span', {}, label), el);
}

let groups = 0;
// choice is a row of options of which one is chosen. Each is { value, label, disabled }.
export function choice(label, options, chosen, change, props) {
  const name = `choice-${++groups}`;
  return h('div', { class: 'choice', role: 'radiogroup', 'aria-label': label, ...props }, options.map((o) => h('label', {},
    h('input', { type: 'radio', name, value: String(o.value), checked: o.value === chosen, disabled: o.disabled, onchange: () => change(o.value) }), h('span', {}, o.label))));
}

export function select(label, options, chosen, change, props) {
  return h('label', { class: 'field' }, h('span', {}, label),
    h('select', { onchange: (e) => change(e.target.value), ...props }, options.map(([value, text]) => h('option', { value, selected: value === chosen }, text))));
}

export const alarm = (text) => h('p', { class: 'alarm', role: 'alert' }, text);

// confirm asks once before something that ends work. It resolves to true or false.
export function confirm(title, text, yes, tone = 'danger') {
  return new Promise((resolve) => {
    const box = h('dialog', { 'aria-label': title, onclose: () => { box.remove(); resolve(box.returnValue === 'yes'); } },
      h('h2', {}, title), h('p', {}, text),
      h('div', { class: 'actions' }, button('Not now', () => box.close('no')), button(yes, () => box.close('yes'), { tone })));
    document.body.append(box);
    box.showModal();
  });
}

// ask opens a small form with one text field. `send` may throw to keep it open.
export function ask(title, label, yes, send, { optional = false, most = 60 } = {}) {
  const field = h('input', { type: 'text', maxlength: most, required: !optional });
  const problem = h('div', {});
  const submit = async (event) => {
    event.preventDefault();
    if (!field.value.trim() && !optional) return;
    try {
      await send(field.value.trim());
      box.close();
    } catch (err) {
      problem.replaceChildren(alarm(err.message));
    }
  };
  const box = h('dialog', { 'aria-label': title, onclose: () => box.remove() }, h('form', { onsubmit: submit }, h('h2', {}, title),
    h('label', { class: 'field' }, h('span', {}, label), field), problem,
    h('div', { class: 'actions' }, button('Cancel', () => box.close()), h('button', { class: 'button primary' }, yes))));
  document.body.append(box);
  box.showModal();
}
