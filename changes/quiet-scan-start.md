# Start scans without disturbing the HackRF

## Fixed

- **Scans** switch the amplifier and the antenna's supply off before they start, and no longer right after. With the
  HackRF firmware 2026.01.3 the old way could disturb the chip that receives everything below 2.17 GHz. That is a likely
  cause of a HackRF that receives only noise until it is restarted. It is not proven. See
  [the adapter](../docs/specs/HARDWARE_ADAPTER.md#hackrf_sweep-facts).

## Handoff

Each scan with a HackRF now opens it once more, to switch both off while it rests (`aetherrf-rx -d SERIAL -o`).
`TestObserve` and `TestLiveSweepRunsUntilItIsFinished` expected `-a 0 -p 0` in the arguments of `hackrf_sweep`, and now
expect that they are missing. Four new tests check that both are off before every scan, that nothing is measured if
that fails, that it waits while another HackRF is being opened, and that the sweep says it itself where `aetherrf-rx` is
missing. All tests passed with the race detector, 451 scenarios among them, and the image builds.

The cause was found by reading the firmware's source. No radio was connected.

### Not verified

- Whether the loss of signal stays away. That takes some days with a radio.
- How much longer a scan takes, probably some tenths of a second.
- With the amplifier or the bias-tee on, a scan still switches during its first sweep, and the chance stays.
