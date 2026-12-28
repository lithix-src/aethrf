// The station's radios, and which of them the person wants to use. With one radio nothing of
// this is shown and nothing of it is sent.
import { running, state } from './store.js';

let choice = ''; // Empty means any that is free. It is kept until the page is loaded again.

export const several = () => state.radios.length > 1;
export const radio = (id) => state.radios.find((r) => r.id === id);
// A radio that was removed has no name any more, and its records keep its ID.
export const radioName = (id) => radio(id)?.name || id;
export const isBroken = (r) => ['error', 'unavailable'].includes(r.state);
export const isBusy = (r) => Boolean(r.active_job_id || r.stop_requested);
export const broken = () => state.radios.filter(isBroken);

export const chosenRadio = () => (several() && radio(choice) ? choice : '');
export const chooseRadio = (id) => { choice = id; };

// shownRadio is whose spectra a chart shows. Those of two radios do not belong in one chart,
// because their antennas differ.
export const shownRadio = () => chosenRadio() || (several() ? 'main' : undefined);

// onRadio is what a request needs to use the chosen radio.
export const onRadio = () => (chosenRadio() ? { receiver_id: chosenRadio() } : {});

// allBusy returns a job that a new scan would have to wait for.
export function allBusy() {
  const candidates = chosenRadio() ? [radio(choice)] : state.radios.filter((r) => !isBroken(r));
  if (!running() || !candidates.every(isBusy)) return undefined;
  return state.jobs.find((j) => j.id === candidates[0]?.active_job_id) || running();
}
