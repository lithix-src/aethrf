// What the local agent remembers for whoever is signed in: their notes, what happened lately and the earlier
// questions, exactly as the model gets them. It is read when someone opens it. Notes are changed and deleted
// here, and added here or with “remember that …” in the chat. Nothing of it is evidence.
import { h, region, swap } from '../lib/dom.js';
import { get, post, remove, replace } from '../lib/api.js';
import { plural, when } from '../lib/format.js';
import { alarm, button, confirm } from './fields.js';

const root = '/v1/memory/notes';
const LONGEST = 300;

// given says what of it belonged to an answer.
export function given(memory) {
  if (!memory || memory.did) return null;
  const parts = [memory.notes && plural(memory.notes, 'note'), memory.lately && `${plural(memory.lately, 'line')} about lately`, memory.discussions.length > 0 && 'an earlier discussion'].filter(Boolean);
  return parts.length > 0 && h('p', { class: 'dim small', 'data-testid': 'from-memory' }, `From its memory it got ${parts.join(', ').replace(/, ([^,]*)$/, ' and $1')}. That is no evidence.`);
}

// memoryPanel is folded until someone wants to see it. name() is what the agent is called.
export function memoryPanel(name) {
  let now = null; // { notes, most_notes, discussions, lately }
  let editing = '';
  const problem = h('div', {});
  const load = async () => {
    const [memory, lately] = await Promise.all([get('/v1/memory'), get('/v1/lately')]);
    now = { ...memory, lately: lately.items };
  };
  async function attempt(work) {
    try { if (work) await work(); await load(); swap(problem); } catch (err) { swap(problem, alarm(err.message)); return false; }
    editing = '';
    draw();
    return true;
  }

  // field is for a text of a note, new or changed.
  function field(label, value, yes, send, back) {
    const text = h('textarea', { rows: 2, maxlength: LONGEST, 'aria-label': label, placeholder: 'For example: the antenna is on the balcony' });
    text.value = value;
    const go = async () => { if (text.value.trim() && await attempt(() => send(text.value)) && !back) text.value = ''; };
    text.addEventListener('keydown', (e) => { if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) { e.preventDefault(); go(); } });
    return h('div', { class: 'compose' }, text, h('div', { class: 'actions' }, button(yes, go, { tone: 'small' }), back && button('Cancel', back, { tone: 'small' })));
  }

  const note = (n) => (editing === n.id
    ? h('li', {}, field('Correct the note', n.text, 'Keep it', (text) => replace(`${root}/${n.id}`, { text }), () => { editing = ''; draw(); }))
    : h('li', { 'data-testid': 'note' }, h('div', {}, h('strong', {}, n.text), h('span', { class: 'dim small' }, when(n.changed_at))),
      h('div', { class: 'actions' }, button('Correct', () => { editing = n.id; draw(); notes.querySelector('li textarea')?.focus(); }, { tone: 'small', 'aria-label': `Correct “${n.text}”` }),
        button('Delete', () => attempt(() => remove(`${root}/${n.id}`)), { tone: 'small quiet-danger', 'aria-label': `Delete the note “${n.text}”` }))));

  async function all() {
    if (await confirm('Delete all notes?', `${name()} forgets all ${now.notes.length} for good. Discussions stay until you delete them.`, 'Delete all')) attempt(() => remove(root));
  }

  const notes = region({}, () => [now, editing], () => now && [
    now.notes.length > 0 ? h('ul', { class: 'list' }, now.notes.map(note)) : h('p', { class: 'soft small' }, 'You have not asked it to remember anything yet.'),
    now.notes.length > 1 && button('Delete all', all, { tone: 'small quiet-danger' })]);
  const lately = region({ 'data-testid': 'lately', class: 'stack' }, () => [now], () => now && [h('h3', {}, 'Happened here in the last 7 days'),
    now.lately.length > 0 ? h('ul', { class: 'list' }, now.lately.map((x) => h('li', {}, h('div', {}, x.text, h('div', { class: 'dim small' }, when(x.at)))))) : h('p', { class: 'soft small' }, 'Nothing that the station would tell it.')]);
  const adding = field('Something to remember', '', 'Remember it', (text) => post(root, { text }));
  const draw = () => { notes.update(); lately.update(); };

  const title = h('summary', {});
  const el = h('details', { 'data-testid': 'memory', ontoggle: () => { if (el.open) attempt(); } }, title,
    h('p', { class: 'soft small' }, 'It gets this with every question, also after a restart. Add to it here, or say “remember that …” and “forget …”. It is what you said and no evidence, and it is kept until you delete it. Do not write where you live or a password in it.'),
    problem, notes, adding, lately, h('p', { class: 'soft small' }, 'It also knows your last questions, which are under Earlier discussions.'));
  // update reads it again if someone looks at it and a question may have changed it.
  el.update = () => { title.textContent = `What ${name()} remembers`; if (el.open) attempt(); };
  el.update();
  return el;
}
