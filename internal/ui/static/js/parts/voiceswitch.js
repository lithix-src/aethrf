// Turns speech on and off, and shows how far the download of its voices is.
import { h, region, swap } from '../lib/dom.js';
import { replace } from '../lib/api.js';
import { bytes } from '../lib/format.js';
import { isOwner } from '../lib/store.js';
import { took, voice } from '../lib/voice.js';
import { alarm, button, confirm, note } from './fields.js';

const working = ['downloading', 'starting'];
const complete = (d) => d.bytes === d.total_bytes;

function progress({ state, download: d }) {
  if (state === 'starting') return h('p', { role: 'status' }, 'The voices are being loaded. This takes up to a minute.');
  const part = d.bytes / d.total_bytes;
  return [h('div', { class: 'progress', role: 'progressbar', 'aria-label': 'Downloaded', 'aria-valuenow': Math.round(part * 100), 'aria-valuemin': 0, 'aria-valuemax': 100, vars: { '--done': `${part * 100}%` } }, h('span', {})),
    h('div', { class: 'under-chart soft' }, h('span', { 'data-testid': 'voice-bytes' }, `${bytes(d.bytes)} of ${bytes(d.total_bytes)}`), d.unpacking && h('span', {}, 'Checking and unpacking')),
    h('p', { class: 'soft small' }, 'You can leave this page. The station goes on, also after a restart.')];
}

// voiceSwitch is for a station that can turn it on and off while it runs, and shows only what can be done now.
export function voiceSwitch() {
  const problem = h('div', { role: 'status' });
  const turn = (on, more) => async (e) => {
    const pressed = e.currentTarget;
    pressed.disabled = true;
    swap(problem);
    try { took(await replace('/v1/admin/voice', { on, ...more })); } catch (err) { swap(problem, alarm(err.message)); } finally { pressed.disabled = false; }
  };
  const clear = async (e) => {
    const pressed = { currentTarget: e.currentTarget };
    if (await confirm('Delete the voices?', `This frees ${bytes(voice.about.download.disk_bytes)} on the disk of the station. Turning voice on again downloads them once more.`, 'Delete them')) turn(false, { delete_download: true })(pressed);
  };
  const body = region({ class: 'stack' }, () => [voice.about?.state, voice.about?.download, voice.about?.detail], () => {
    const { about } = voice;
    if (!about?.can_switch) return null;
    const { state, download: d } = about;
    if (!isOwner()) return state === 'off' ? h('p', { class: 'soft' }, 'The owner of the station can turn it on.') : working.includes(state) && progress(about);
    if (state === 'off') {
      return [h('p', {}, complete(d) ? 'Its voices are on the disk of the station already.' : `The station downloads the voices once, from GitHub: ${bytes(d.total_bytes - d.bytes)}. They take ${bytes(d.disk_bytes)} on its disk, and up to 1.5 GB of memory while voice is on.`),
        h('div', { class: 'actions' }, button('Turn voice on', turn(true), { tone: 'primary', mark: 'mic' }), d.bytes > 0 && button('Delete the voices', clear, { tone: 'small' }))];
    }
    if (d.failed) return [note('It did not work', about.detail, 'warn', 'warn'), h('div', { class: 'actions' }, button('Try again', turn(true), { tone: 'primary' }), button('Turn voice off', turn(false)))];
    return [working.includes(state) && progress(about), h('div', { class: 'actions' }, button(state === 'downloading' ? 'Stop' : 'Turn voice off', turn(false), { tone: 'small' }))];
  });
  return { el: h('div', { 'data-testid': 'voice-switch' }, body, problem), update: () => body.update() };
}
