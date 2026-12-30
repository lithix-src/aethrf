// The station's radios, and which of them the person wants to use. With one radio nothing of
// this is shown and nothing of it is sent.
import { running, state } from './store.js';

let choice = ''; // Empty means any that is free. It is kept until the page is loaded again.

export const several = () => state.radios.length > 1;
export const radio = (id) => state.radios.find((r) => r.id === id);
// A radio that was removed has no name any more, and its records keep its ID.
export const radioName = (id) => radio(id)?.name || id;
export const isBroken = (r) => ['error', 'unavailable'].includes(r.state);
export const isBusy = (r) => Boolean((r.active_job_id && !r.gives_way) || r.stop_requested);
export const broken = () => state.radios.filter(isBroken);

export const chosenRadio = () => (several() && radio(choice) ? choice : '');
export const chooseRadio = (id) => { choice = id; };

// shownRadio is whose spectra a chart shows. Those of two radios do not belong in one chart,
// because their antennas differ.
export const shownRadio = () => chosenRadio() || (several() ? 'main' : undefined);

// onRadio is what a request needs to use the chosen radio.
export const onRadio = () => (chosenRadio() ? { receiver_id: chosenRadio() } : {});

export const rangeOf = (r) => `${r.from_hz / 1e6} to ${r.to_hz / 1e6} MHz`;
export const kindOf = (id) => radio(id)?.kind;

// outOfReach says why the chosen radio cannot do a scan, if it receives only a part of the range.
// Everything but a scan is on frequencies that every kind of radio receives. Television takes a HackRF.
export function outOfReach(recipe, range = recipe?.spectrum_sweep && { from_hz: recipe.spectrum_sweep.start_hz, to_hz: recipe.spectrum_sweep.stop_hz }) {
  const r = radio(chosenRadio());
  if (r && recipe?.class && !r.classes.includes(recipe.class)) return `“${r.name}” cannot do this. Choose another radio, or any that is free.`;
  return r && !reaches(r, range) ? `“${r.name}” receives only ${rangeOf(r)}. Choose another radio, or any that is free.` : '';
}
const reaches = (r, range) => !range || (range.from_hz >= r.from_hz && range.to_hz <= r.to_hz);

// gainWords says what gain a record was made with. An RTL-SDR has one, and a HackRF two.
export const gainWords = (g) => (g.tuner_gain_db === undefined ? `LNA ${g.lna_gain_db} dB, VGA ${g.vga_gain_db} dB` : `Tuner ${g.tuner_gain_db} dB`);

// allBusy returns a job that a new scan of a recipe would have to wait for.
export function allBusy(recipe) {
  const sweep = recipe?.spectrum_sweep;
  const range = sweep && { from_hz: sweep.start_hz, to_hz: sweep.stop_hz };
  const candidates = chosenRadio() ? [radio(choice)] : state.radios.filter((r) => !isBroken(r) && reaches(r, range));
  if (!running() || !candidates.every(isBusy)) return undefined;
  return state.jobs.find((j) => j.id === candidates[0]?.active_job_id) || running();
}
