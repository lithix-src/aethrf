# RTL-SDR beside a HackRF

## Added

- **RTL-SDR receivers.** Add one under **Settings, Radios** beside the HackRF. It scans from 24 to 1766 MHz, plays FM and weather radio, and
  reads aircraft, ships and sensors, while the HackRF does something else. See [RTL-SDR](../docs/RECEIVERS.md#rtl-sdr).
- `from_hz` and `to_hz` of each radio in `GET /v1/receivers` and `aetherrf_get_status`. A scan goes only to a radio that receives all of its
  range, and the page says so before you start one.
- `tuner_gain_db` in `applied_gains` of a record that an RTL-SDR made, instead of the gains of a HackRF.
- `aetherrf-rtl`, a small program of ours that only receives, and `task image:rtl`, which tests it without a radio.

## Upgrading

- `applied_gains` has another form in records of an RTL-SDR. Clients that read `lna_gain_db` there have to allow for its absence.
- The journal gets a new format at the first start. Run `task station:backup` first.

## Handoff

HANDOFF_TEXT

### Not verified

- **A real RTL-SDR.** Every test uses made-up radios, or our program with a stand-in for its library. Reception, the exactness of the clock,
  gains, tuning speed, how well it reads messages, and use through usbipd and WSL are not known.
- The container image with the new program was not built where these tests ran, if the line above does not say so.

### Open edge cases

- The first radio of a station still has to be a HackRF.
- There is no setting for the error of its clock.
- Simulation has no made-up RTL-SDR to try.
