// "Limits": how much the station and its local agent may do. Everyone can read them, and only
// an owner changes them. Nothing changes before "Save".
import { h, swap } from '../lib/dom.js';
import { bytes, plural, span } from '../lib/format.js';
import { get, replace } from '../lib/api.js';
import { isOwner, refresh } from '../lib/store.js';
import { alarm, button, card, choice, note, table } from './fields.js';

const number = (n) => n.toLocaleString('en-US');
// amount says a value as people do: 600 seconds are 10 min.
const amount = (l, n) => (l.unit === 'seconds' ? span(n * 1000) : l.unit === 'tokens' ? `${number(n)} tokens` : number(n));
const groups = [['agent', 'The local agent', 'What the model on your computer may do for one question. A larger model or a graphics card with more memory can do more.'],
  ['station', 'The station', 'What the radios and the queue may do, whoever asks.']];

// measured says what the suggestion is based on.
function measured({ processors, memory_bytes: memory, model }) {
  const seen = [plural(processors, 'processor'), memory && `${bytes(memory)} of memory`, model && `the test of ${model.name}`].filter(Boolean);
  return `The station can see ${seen.join(', ')}.`;
}

export async function limitsPage() {
  let now = await get('/v1/limits');
  let draft;
  const undo = () => { draft = { size: now.size, own: Object.fromEntries(now.limits.filter((l) => l.own).map((l) => [l.name, l.value])) }; };
  undo();
  const valueOf = (l) => draft.own[l.name] ?? l.sizes[draft.size];
  const changed = () => draft.size !== now.size || now.limits.some((l) => valueOf(l) !== l.value || (l.name in draft.own) !== l.own);
  const outcome = h('div', { role: 'status' });
  const sizes = h('div', { class: 'stack' });
  const save = button('Save', async () => {
    save.disabled = true;
    try {
      now = await replace('/v1/admin/limits', draft);
      undo();
      paint();
      swap(outcome, h('p', { class: 'good' }, 'Saved. It holds from the next question and the next scan on.'));
      await refresh();
    } catch (err) { swap(outcome, alarm(err.message)); save.disabled = false; }
  }, { tone: 'primary' });
  const back = button('Undo changes', () => { undo(); paint(); swap(outcome); });

  function set(l, n) {
    if (n === l.sizes[draft.size]) delete draft.own[l.name];
    else draft.own[l.name] = n;
    swap(outcome);
    paint();
  }

  const painters = [];
  function row(l) {
    const said = h('div', { class: 'small' });
    const field = isOwner() && h('input', { type: 'number', inputmode: 'numeric', min: l.minimum, max: l.maximum, step: 1, 'aria-label': l.title, onchange: () => {
      if (field.reportValidity() && field.value !== '') set(l, Number(field.value));
      else if (field.value === '') { delete draft.own[l.name]; paint(); }
    } });
    const usual = button('', () => { delete draft.own[l.name]; swap(outcome); paint(); }, { tone: 'small quiet' });
    painters.push(() => {
      const n = valueOf(l);
      if (field) field.value = n;
      swap(said, field ? l.unit === 'count' ? '' : amount(l, n) : h('strong', {}, amount(l, n)));
      usual.textContent = `Back to ${amount(l, l.sizes[draft.size])}`;
      usual.hidden = !isOwner() || !(l.name in draft.own);
    });
    return h('tr', { 'data-testid': 'limit', 'data-name': l.name }, h('td', {}, h('strong', {}, l.title), h('div', { class: 'soft small' }, l.about)), h('td', { class: 'amount' }, h('div', {}, field, said, usual)),
      h('td', {}, amount(l, l.default)), h('td', {}, `${amount(l, l.minimum)} to ${amount(l, l.maximum)}`));
  }

  function paint() {
    painters.forEach((f) => f());
    swap(sizes, choice('Size of the computer', now.sizes.map((s) => ({ value: s.size, label: s.title, disabled: !isOwner() })), draft.size, (size) => { draft.size = size; swap(outcome); paint(); sizes.querySelector(':checked')?.focus(); }),
      h('p', { class: 'soft' }, now.sizes.find((s) => s.size === draft.size).about), Object.keys(draft.own).length > 0 && h('p', { class: 'soft small' }, `${plural(Object.keys(draft.own).length, 'limit')} below set by itself. The others follow the size.`));
    save.disabled = !changed();
    back.hidden = !changed();
  }

  const tables = groups.map(([group, title, about]) => card({ is: 'set' }, h('h2', {}, title), h('p', { class: 'soft' }, about),
    table(['', 'Now', 'Usual', 'Allowed'], now.limits.filter((l) => l.group === group).map(row), { class: 'limits' })));
  paint();
  const s = now.suggestion;
  const named = s && now.sizes.find((one) => one.size === s.size).title;
  return h('div', { class: 'stack' },
    card({ is: ['act', 'Choose'], 'data-testid': 'size' }, h('h2', {}, 'How big is your computer?'), sizes, !isOwner() && h('p', { class: 'dim small' }, 'Only the owner can change the limits.'),
      s && h('details', { 'data-testid': 'suggestion' }, h('summary', {}, `The station suggests: ${named}`), h('div', { class: 'stack' }, s.reasons.map((r) => h('p', { class: 'soft' }, r)), h('p', { class: 'dim small' }, `${measured(s.measured)} It changes nothing by itself.`)))),
    tables, note('', 'These are not here because they are no question of computing power: the station only receives, what each login may do, which signals can be played, and the emergency stop.', '', 'lock'),
    isOwner() && h('div', { class: 'savebar', 'data-testid': 'save-limits' }, h('div', { class: 'actions' }, save, back), outcome));
}
