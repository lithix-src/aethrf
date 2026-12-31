# Hardware adapter

The interface is from WP1, the adapters from [WP3](../plans/WP3.md), live sessions and
listening from [WP6](../plans/WP6.md), and reading messages from [WP9](../plans/WP9.md):
`internal/receiver/hackrf` for the radio and `internal/receiver/simulated` for simulation.

## Receiver interface

`internal/receiver.Receiver` takes a typed `Request` and returns `Evidence` or an error.

- Receive-only by shape: a request has no transmit field, command string or path.
- `Observe` returns soon after its context ends. The station never starts a second
  observation while one is still in flight.
- A receiver that ignores its deadline by 5 s is `unresponsive`. Its late result is
  discarded, and it gets 30 s to settle before the next observation.
- Evidence states what was *applied*, read back or passed on the command line, not
  what was asked for.
- A live request has no end of its own. Closing `Finish` asks for what was measured until
  then. A program that ends without being asked, or measures nothing for 5 s, is a fault.
- A `*receiver.Fault` says why there is no evidence. An adapter never substitutes
  simulated data.

| Fault kind | Reasons |
| --- | --- |
| `hardware_fault` | `device_not_found`, `usb_disconnected`, `device_identity_mismatch`, `timeout`, `unresponsive`, `tool_failure` |
| `receiver_unavailable` | `adapter_unavailable`, `tool_missing`, `adapter_error`, `access_denied`, `device_busy`, `firmware_too_old`, `device_ambiguous`, `source_unreachable`, `address_not_private`, `source_not_trusted`, `network_too_slow` |

An error that is not a `*Fault` is recorded as `receiver_unavailable` / `adapter_error`.
We do not blame hardware without evidence.

## Device identity

The station remembers the serial of the first HackRF that produced evidence, in the live
journal, and passes it to the receiver with every request. Any other board is refused with
`device_identity_mismatch`, and `GET /v1/station` shows both serials. To accept a new board,
an owner or a client with `manage` names it with `PUT /v1/admin/receiver`.

Until a board has worked there is nothing to compare with. If exactly one is connected, it
is used. If several are, the fault is `device_ambiguous`, and `PUT /v1/admin/receiver`
settles it. Simulation has no identity to check.

This is the first radio, `main`. Each [further one](../RECEIVERS.md) is registered with its serial and refuses every other board
in the same way. A HackRF that belongs to another registered radio is never a reason for `device_ambiguous`.
`receiver.Host` lists what is plugged in from `/sys/bus/usb/devices` and opens nothing for it.

`aetherrf-rx -d SERIAL -r` [restarts](../plans/RESTART_RADIO.md) one board with `hackrf_reset()`. The adapter waits until the system lists it again, and
checks it as before a first observation. The station does not use the radio meanwhile.

## Profile classes

| Class | Tool | v1 |
| --- | --- | --- |
| `spectrum_sweep` | `hackrf_sweep` | works |
| `broadcast_audio` | `aetherrf-rx` | works |
| `broadcast_tv` | `aetherrf-rx`, read by `internal/atsc`, and `ffmpeg` | works for some seconds at a time; the quicker reading since is not confirmed |
| `iss_sstv` | `aetherrf-rx`, read by `internal/sstv` | built, not yet tried with a radio |
| `narrowband_iq` | `hackrf_transfer -r` | seam only |
| `maritime_ais` | `aetherrf-rx`, read by `internal/ais` | built, not yet tried with a radio |
| `ism_sensors` | `aetherrf-rx`, read by `rtl_433` and `internal/devices` | built, not yet tried with a radio |
| `aviation_adsb` | `aetherrf-rx`, read by `internal/adsb` | works |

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

## `broadcast_audio` parameters

`frequency_hz` must be in FM radio or on a NOAA weather channel. `internal/bands` decides, and
[the table](../BANDS.md) shows it. `seconds` is 5 to 120. Gains are those of a sweep.

[`aetherrf-rx`](../../tools/aetherrf-rx/aetherrf-rx.c) is our own program, because
`hackrf_transfer` can also transmit. It takes a serial, a center, rate, filter and gains, and
writes samples until `SIGTERM`. It refuses a center outside of the two bands by itself, unless `-u` names
one of the three kinds of messages, television or the pictures below.

- The adapter samples at 8 MS/s behind a 6 MHz filter, 300 kHz below the station: a HackRF
  has a false signal at its center.
- The board counts how often USB was too slow. That is read before stopping, needs USB API
  1.06, and is unknown on older firmware.
- No data for a second, or a stream that stops, ends it with exit code 1.
- `task image:rx` tests it against the same stand-in for `libhackrf`. Listening with a
  HackRF One has worked ([handoff](../../HANDOFF.md#with-a-radio)). Lost samples there are unknown.

### Several at once

One run of `aetherrf-rx` can serve [several broadcasts](../SEVERAL_BROADCASTS.md). The station calls `Observe` for each, with the same
`CenterHz`, also while others run.

- The center is the one of the first broadcast, 300 kHz below it, so the program opens nothing new. It ends with the last one.
- FM and weather stations fit up to 3 MHz from the center with a HackRF and 0.9 MHz with an RTL-SDR, less half of their own width,
  and not on the center itself. `internal/reception` decides. For television the whole filter belongs to one channel, which is
  read once for all of its programs.
- For [two television channels](../SEVERAL_BROADCASTS.md#two-television-channels) the station gives another `CenterHz`: the border between them. The
  program ends, starts again with 20 MS/s behind a 14 MHz filter, and everybody goes on. `television.interrupted` has the time from the
  last sample to the first one after it. A center that loses a channel that someone watches is refused.
- Each has its own start, end, sink and evidence. Samples are never kept for one that comes later.
- `dropouts` is counted from the start of the program to its end. So it is stated only for a broadcast that was there all the time, or
  if there were none.
- A failure of one, such as its `ffmpeg`, is a fault with `Alone`. It ends that job, and is no fault of the radio. A fault of the radio
  reaches all of them.
- Only the time in which the program sends nothing counts for a stall, not what this computer needs for the samples.

## `broadcast_tv` parameters

`frequency_hz` is any frequency of a television channel from 2 to 36, and becomes the middle of it. `program` chooses one of the
programs in it, and without it the first that is not encrypted is shown. `seconds` is 5 to 120. Gains are those of a sweep.

- 12 MS/s behind a 7 MHz filter, 300 kHz below the middle, so that [stronger channels beside it](../plans/WP15.md#beside-stronger-channels) do
  not fold into it. When its 4 seconds of samples are full, it leaves out half of them in one piece. `aetherrf-rx` opens only the middles of these channels, and at
  20 MS/s only the borders between two that touch, only with `-u tv`, and then nothing else.
- `internal/atsc` finds the station, removes echoes and corrects errors. A damaged packet is counted and never passed on as good.
- `ffmpeg` gets the packets of one program on its standard input and writes H.264 and AAC. It opens no file, network or
  device. What it says goes to the log only if it fails.
- Without `ffmpeg` the class is not available, and the others are. If it stops by itself, the fault is
  `receiver_unavailable` / `adapter_error`.
- Nothing received is evidence and no fault. A computer that is too slow loses samples, which `dropouts` counts.

## `iss_sstv` parameters

`frequency_hz` is 437.55 or 145.8 MHz, and `seconds` 5 to 900. Gains are those of a sweep.

- The same sampling as for listening, centered 300 kHz below. `aetherrf-rx` opens 100 kHz around these two centers, only with
  `-u iss`, and then nothing else.
- `internal/sstv` follows the signal up to 10 kHz to either side, because the speed of the space station shifts it.
- Read are Robot 36, PD 120 and PD 180. What did not arrive stays empty. No picture is evidence and no fault.
- The sound is only in memory, on its way to a picture. Nothing gives it out.

## `aviation_adsb` parameters

`seconds` is 5 to 300. Gains are those of a sweep. There is no frequency: it is 1090 MHz.

- The same sampling as for listening, 8 MS/s centered on 1089.7 MHz. One bit is 8 samples.
- `aetherrf-rx` opens that range, 1089 to 1091 MHz, only with `-u adsb`, and then nothing else.
- Read are formats 11, 17 and 18, of which the last only if the sender speaks for itself. The
  24-bit checksum must be right. Nothing is repaired.
- Not read: heights in steps of 100 feet, positions on the ground, and airspeed.

## `maritime_ais` parameters

`seconds` is 5 to 600. Gains are those of a sweep. There is no frequency: it is both AIS channels,
161.975 and 162.025 MHz.

- 8 MS/s centered on 161.7 MHz. Each channel is filtered and brought to 64 kHz.
- `aetherrf-rx` opens that range, 161.5 to 161.9 MHz, only with `-u ais`, and then nothing else.
- Read are the types 1 to 5, 9, 18, 19, 21 and 24. The 16-bit checksum must be right. Nothing is
  repaired.

## `ism_sensors` parameters

`frequency_hz` is 315, 319.5, 345, 390, 433.92 or 915 MHz, and `seconds` 5 to 600. Gains are those
of a sweep.

- 8 MS/s, centered 300 kHz below. 90 kHz on either side are kept at 250 kHz, and at 915 MHz 400 kHz
  at 1 MHz.
- `aetherrf-rx` opens 200 kHz around each of these centers, only with `-u ism`, and then nothing else.
- `rtl_433 -c 0 -r cs16:- -s RATE -F json -M level -M time:usec -C si` gets the samples on its
  standard input. It opens no radio, and reads no configuration file.
- What it prints holds codes. It goes to `internal/devices`, and neither into the log nor into a fault.
- Without `rtl_433` the class is not available, and the others are. If it stops by itself, the fault
  is `receiver_unavailable` / `adapter_error`.

## RTL-SDR

`aetherrf-rtl` serves the same classes with an RTL-SDR, from 24 to 1766 MHz, except `broadcast_tv`: a channel is wider than what it receives. [Why it is like this](../plans/WP14_RTLSDR.md).

- It opens only the radio whose whole serial is the one that was named, and none if two have it.
- `-r LOW:HIGH -n BINS` scans and prints rows like those of `hackrf_sweep`. Only power leaves the program. It samples at 2.4 MS/s, keeps
  2 MHz of each step and stays 8 ms. One pass stands for up to 20 sweeps of the recipe, and `averaged_sweeps` has the passes.
- `-f CENTER` writes samples, only around public broadcasts or, with `-u`, the places above. `internal/receiver/hackrf` brings them to
  8 MS/s, so everything after that is the same. 1.8 MHz of the live spectrum is filled, and the rest is without data.
- The gain is the tuner's step closest to LNA plus VGA. It is read back from the library. There is no amplifier: a recipe or
  override with `amp_enabled` still runs, without one.
- Two of these programs never look for their radio at the same moment, because looking opens each one briefly.
- Faults have the same reasons, except `firmware_too_old` and `device_ambiguous`.

### On another computer

With `-t IP:PORT` the same program receives from `rtl_tcp`, for the kind `rtl_tcp`. [Why it is like this](../plans/WP14_NETWORK.md).

- The station looks up the name, takes the first private address and passes on that number. The program takes nothing but a number.
- It sends only these commands: frequency, rate, gain, test mode, and AGC and the supply for an antenna amplifier, both off.
- After tuning it leaves out what was received before. The test mode of the radio shows how long that is on the way.
- The gain is the closest step in the list of its tuner. It is sent, and nothing reads it back.
- Evidence names the address in the place of a serial, inside of the station only. The API shows neither with a record.
- With a [key](../RECEIVERS.md#on-another-computer), `internal/radiolink` connects through TLS to `aetherrf share-radio` there, and the program gets the
  connection as `-t fd:3`. What passes inside is the same. Without protection it does not go on: `source_not_trusted`.
- A failing network is always `receiver_unavailable`, and `detail` never has the address.

## Live sweeps

A live sweep is `hackrf_sweep` without `-N`. It then sweeps until `SIGTERM`.

## `hackrf_sweep` facts

Read from the upstream source (`greatscottgadgets/hackrf`, tag `v2026.01.3`, 2026-12-24).
What the programs print and how they exit was also checked by running Ubuntu's build of
them against a stand-in for `libhackrf`, in [`tests/hackrf-tools`](../../tests/hackrf-tools/capture.sh).
A sweep with a HackRF One has worked with firmware and tools 2026.01.3
([handoff](../../HANDOFF.md#verified)), but the facts below were not checked one by one on it.

- Sample rate is fixed at 20 MS/s and the baseband filter at 15 MHz. The sample rate
  and filter control in the UI spec therefore cannot apply to a sweep. It applies to
  `narrowband_iq`. For a sweep the UI should show both as fixed.
- `-f` takes whole MHz, and the span is rounded **up** to a multiple of 20 MHz. An
  88 to 108 MHz request fits exactly. Trim anything wider to the requested range.
- `-w` accepts 2445 to 5000000 Hz. The tool adjusts it, so record the `hz_bin_width`
  it reports, not the one requested.
- Output rows are not in frequency order: 2400-2405, 2410-2415, 2405-2410.
- Row timestamps are local time with no zone. Run it with `TZ=UTC`.
- Never rely on the tool's defaults for the amplifier and the bias-tee. With `-a 0 -p 0` it switches them off
  after sweeping started. Firmware 2026.01.3 then writes to the mixer from an interrupt, maybe in the middle of
  another write to it, and does not write every register again before its next start. That is read from its
  [source](https://github.com/greatscottgadgets/hackrf/blob/v2026.01.3/firmware/hackrf_usb/usb_api_transceiver.c), and a
  [later change](https://github.com/greatscottgadgets/hackrf/commit/b1bfc24) that no release has yet ends it. Nobody has seen it happen on a radio.
  So `aetherrf-rx -d SERIAL -o` switches both off before every sweep, while the board rests, and the sweep starts without
  the two options. If that fails, nothing is swept. Without `aetherrf-rx`, or with one of them on, the tool still gets both.
- Always pass `-d <serial>`, `-N <sweeps>` and a deadline.
- **The exit code cannot be trusted.** If the board disappears during a sweep, the tool
  prints `hackrf_is_streaming() result:` and still exits with 0. Success is the line
  `Total sweeps: N` with the number that was asked for.
- If no data arrives for a second, it prints `Couldn't transfer any data` and exits with 1.
- The amplifier and bias-tee are switched **after** sweeping starts, so with either of them
  on, the first sweep is partly measured without it. The adapter asks for one more and
  throws the first away.
- A failure to set the LNA or VGA gain is not reported. The tool also cannot read them back.
- The number of FFT bins is rounded up to 4 more than a multiple of 8. A requested width of
  100 kHz becomes 20 MHz / 204 = 98.04 kHz. Each row holds a quarter of them, for 5 MHz.
- `SIGTERM` ends it cleanly.
- Needs device firmware with USB API 1.04, first released in 2021.03.1. libhackrf
  refuses `hackrf_start_rx_sweep` on anything older, while `hackrf_info` still works.

Filter bandwidths the MAX2837 supports, in MHz: 1.75, 2.5, 3.5, 5, 5.5, 6, 7, 8, 9,
10, 12, 14, 15, 20, 24, 28.

## Pre-flight checks

The adapter runs `hackrf_info` before its first observation, and again after any fault or
failed sweep. It turns what it finds into a fault that says what to do. `detail` is a few
plain sentences. Clients branch on `reason`.

| Condition | Kind and reason | What `detail` must tell the user |
| --- | --- | --- |
| `hackrf_info` or `hackrf_sweep` is not installed | `receiver_unavailable`, `tool_missing` | Which program is missing |
| No board found, on Linux | `hardware_fault`, `device_not_found` | Check cable and power; with a PortaPack, choose HackRF mode |
| No board found, in WSL | `hardware_fault`, `device_not_found` | Also: `usbipd list` on Windows must show `1d50:6089` as `Attached` |
| Board found, opening it is denied | `receiver_unavailable`, `access_denied` | Fix the udev rule and `plugdev` group. Never advise running as root |
| Board is in use by another program | `receiver_unavailable`, `device_busy` | Close the other program |
| USB API below 1.04 | `receiver_unavailable`, `firmware_too_old` | The installed and the required version, and where the update guide is |
| Several boards, and none is expected yet | `receiver_unavailable`, `device_ambiguous` | Their serials, and how to choose |
| Serial differs from the expected one | `hardware_fault`, `device_identity_mismatch` | Which serial was expected and found |

- WSL is recognized by `microsoft` in `/proc/version`, which also works in a container.
- The `receiver_unavailable` reasons are not hardware failures: the board is fine and the
  station cannot use it.
- `hackrf_info` reports the same error (-1000) for a denied and for a busy board. Only the
  denied one has no `Serial number` line, and that is how the adapter tells them apart.
- `hackrf_sweep` reports a refused open like a missing board (-5). So its message alone
  never decides the fault: the adapter asks `hackrf_info` again.
- USB IDs: HackRF One `1d50:6089`; DFU recovery mode `1fc9:000c`. `1d50:604b` is the
  older Jawbreaker board, not a mode of the HackRF One.
- The station never writes firmware.

User-facing guidance is in [Windows and WSL](../WINDOWS_WSL.md) and
[Deployment](../DEPLOYMENT.md).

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
SoapySDR-based receiver is one more adapter that runs one fixed program, receive-only,
with typed parameters. Nothing accepts a device string or arguments from a client.
