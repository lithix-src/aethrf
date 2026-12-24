// Describes a recipe in plain words, from its frequencies. It says what the band is used
// for, never what a station has identified.
import { range } from './format.js';

const bands = [
  [88, 108, 'FM radio stations'], [118, 137, 'the aircraft voice band'], [137, 138, 'weather satellites'],
  [161, 163, 'the ship tracking (AIS) channels'], [314, 316, 'remote controls and sensors around 315 MHz'],
  [430, 440, 'weather stations and other small wireless sensors around 433 MHz'], [902, 928, 'smart meters and sensors around 915 MHz'],
  [1085, 1095, 'aircraft position signals at 1090 MHz'], [2400, 2500, 'Wi-Fi, Bluetooth and other 2.4 GHz devices'],
];

export function covers(sweep) {
  const [low, high] = [sweep.start_hz / 1e6, sweep.stop_hz / 1e6];
  const hit = bands.find(([a, b]) => low >= a && high <= b) || bands.find(([a, b]) => low < b && high > a);
  return hit ? hit[2] : null;
}

export function describe(profile) {
  const sweep = profile.spectrum_sweep;
  if (!sweep) return 'A kind of measurement this page cannot describe.';
  const area = covers(sweep);
  const what = area ? `Measures signal strength across ${area}.` : `Measures signal strength from ${range(sweep)}.`;
  return sweep.sweeps > 1 ? `${what} Repeats ${sweep.sweeps} times for a steadier reading.` : what;
}

export const later = {
  narrowband_iq: ['Raw signal snapshot', 'Short recordings for detailed offline inspection.'],
  maritime_ais: ['Ship tracking', 'Reads ship positions from AIS radio messages, such as ferries on Puget Sound.'],
  ism_sensors: ['Sensor readings', 'Reads values from nearby wireless weather stations and sensors.'],
  aviation_adsb: ['Aircraft tracking', 'Reads aircraft positions at 1090 MHz.'],
};
