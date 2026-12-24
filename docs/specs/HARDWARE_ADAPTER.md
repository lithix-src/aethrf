# Hardware adapter

WP1 defines the interface. WP3 implements it.

## Receiver interface

`internal/receiver.Receiver` takes a typed `Request` and returns `Evidence` or an error.

- Receive-only by shape: a request has no transmit field, command string or path.
- `Observe` returns soon after its context ends. The station never starts a second
  observation while one is still in flight.
- A receiver that ignores its deadline by 5 s is `unresponsive`. Its late result is
  discarded, and it gets 30 s to settle before the next observation.
- Evidence states what was *applied*, read back or passed on the command line, not
  what was asked for.
- A `*receiver.Fault` says why there is no evidence. An adapter never substitutes
  simulated data.

| Fault kind | Reasons |
| --- | --- |
| `hardware_fault` | `device_not_found`, `usb_disconnected`, `device_identity_mismatch`, `timeout`, `unresponsive`, `tool_failure` |
| `receiver_unavailable` | `adapter_unavailable`, `tool_missing`, `adapter_error` |

An error that is not a `*Fault` is recorded as `receiver_unavailable` / `adapter_error`.
We do not blame hardware without evidence.

## Profile classes

| Class | Tool | v1 |
| --- | --- | --- |
| `spectrum_sweep` | `hackrf_sweep` | ships in WP3 |
| `narrowband_iq` | `hackrf_transfer -r` | seam only |
| `maritime_ais` | `AIS-catcher` through SoapySDR | seam only |
| `ism_sensors` | `rtl_433` through SoapySDR | seam only |
| `aviation_adsb` | `readsb` or `dump1090` | seam only |

A new class adds a parameter type and an adapter. It does not change the envelope in
the API: job, provenance, coverage and events stay the same. A class that is only a
seam is listed by `/v1/capabilities` as `available: false`, and config refuses it.

## `spectrum_sweep` parameters

| Field | Bounds | Default |
| --- | --- | --- |
| `start_hz`, `stop_hz` | whole MHz, 1 MHz to 6 GHz, start below stop | required |
| `bin_width_hz` | 10 kHz to 1 MHz | required |
| `sweeps` | 1 to 1000 | 1 |
| `lna_gain_db` | 0 to 40, step 8 | 16 |
| `vga_gain_db` | 0 to 62, step 2 | 20 |
| `amp_enabled` | | false |
| `bias_tee_enabled` | | false |

## `hackrf_sweep` facts for WP3

Read from the upstream source (`greatscottgadgets/hackrf`, main, 2026-12-24). None of
this has been checked on hardware here.

- Sample rate is fixed at 20 MS/s and the baseband filter at 15 MHz. The sample rate
  and filter control in the UI spec therefore cannot apply to a sweep. It applies to
  `narrowband_iq`. For a sweep the UI should show both as fixed.
- `-f` takes whole MHz, and the span is rounded **up** to a multiple of 20 MHz. An
  88 to 108 MHz request fits exactly. Trim anything wider to the requested range.
- `-w` accepts 2445 to 5000000 Hz. The tool adjusts it, so record the `hz_bin_width`
  it reports, not the one requested.
- Output rows are not in frequency order: 2400-2405, 2410-2415, 2405-2410.
- Row timestamps are local time with no zone. Run it with `TZ=UTC`.
- Pass `-a 0` and `-p 0` explicitly. Do not rely on the tool's defaults.
- Always pass `-d <serial>`, `-N <sweeps>` and a deadline.

Filter bandwidths the MAX2837 supports, in MHz: 1.75, 2.5, 3.5, 5, 5.5, 6, 7, 8, 9,
10, 12, 14, 15, 20, 24, 28.

## Simulation isolation

```
<data_dir>/live/journal.db
<data_dir>/simulation/journal.db
```

- The mode is fixed when the daemon starts. There is no runtime switch or fallback.
- A journal is stamped with its mode at creation and refuses to open as the other.
- Database triggers reject an observation or coverage row of the wrong mode.
- A receiver whose mode differs from the station's stops the daemon at startup.

## SoapySDR seam

An adapter registers the profile classes it serves. The station picks by class. A
SoapySDR-based decoder is one more adapter that runs one fixed program, receive-only,
with typed parameters. Nothing accepts a device string or arguments from a client.
