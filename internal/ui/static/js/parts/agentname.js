// The name of the station's agent: what the page calls it, and what someone says to begin a
// question. The station tries a new one itself, because some names are seldom understood.
import { h, swap } from '../lib/dom.js';
import { get, post, replace } from '../lib/api.js';
import { can, isOwner, refresh, state } from '../lib/store.js';
import { alarm, button, card, note } from './fields.js';

const list = (all) => all.map((x) => `“${x}”`).join(', ');

function result({ name, tried, understood, heard_as: as, problems }) {
  const often = `The station said “${name}” to itself and understood it ${understood} of ${tried} times.`;
  if (!problems.length) return note('A good name', often, 'good', 'check');
  return note(problems.includes('often_missed') ? 'It is often missed' : 'Other talk may set it off', [often, as.length && `It took it for ${list(as)}.`,
    problems.includes('everyday_word') && 'Many sentences begin with this word, or another device listens to it.', 'It is saved. A longer or rarer name works better.'].filter(Boolean).join(' '), 'warn', 'warn');
}

// agentName is the card for it. changed() is called after a change.
export function agentName(changed) {
  if (!state.config || !(isOwner() || can('manage'))) return null;
  const field = h('input', { type: 'text', maxlength: 30, value: state.config.ui.agent_name, autocomplete: 'off', spellcheck: false });
  const said = h('div', { role: 'status', 'data-testid': 'name-result' });
  const save = button('Save and try it', async () => {
    const name = field.value.trim();
    save.disabled = true;
    swap(said, h('p', { class: 'soft small' }, 'The station says it to itself and listens. This takes up to 20 seconds.'));
    try {
      await replace('/v1/admin/ui-settings', { advanced_rf_controls: state.config.ui.advanced_rf_controls, agent_name: name });
      await refresh();
      state.me = await get('/v1/me');
      await changed();
      swap(said, result(await post('/v1/admin/agent-name/check', { name })));
    } catch (err) {
      const saved = state.config.ui.agent_name === name;
      swap(said, saved ? note('It is saved', err.reason === 'voice_off' ? 'Speech is off, so the station could not try it.' : `It could not be tried: ${err.message}`, '', 'info') : alarm(err.message));
    } finally { save.disabled = false; }
  });
  return card({ is: 'set', 'data-testid': 'agent-name' }, h('h2', {}, 'Name of your agent'),
    h('p', { class: 'soft' }, 'The page calls it by this name, and so can you: say or type it before what you want. It is the same for everyone who uses this station.'),
    h('label', { class: 'field' }, 'Name', field), h('div', { class: 'actions' }, save), said);
}
