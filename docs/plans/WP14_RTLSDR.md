# WP14 part 2 plan: RTL-SDR

Part of the [plan for several radios](WP14.md). Back to the [README](../../README.md). Proven by
[scenario AJ](../specs/SCENARIOS_MORE.md#aj-an-rtl-sdr-beside-a-hackrf).

## Outcome

An owner adds an RTL-SDR beside the HackRF. It then scans, plays FM and weather radio, and reads aircraft, ships and sensors
like any other radio of the station. So the HackRF is free for what only it can do.

The RTL-SDR as the only radio of a station comes afterwards, because the first radio also decides what the finder, the
reception check and the setup page say.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| Which program opens it? | Our own, [`aetherrf-rtl`](../../tools/aetherrf-rtl/aetherrf-rtl.c), with the system's `librtlsdr` | `rtl_sdr -d 00000001` may open the first radio of the list instead of the one with that serial. `rtl_power` and `rtl_fm` open every frequency for sound |
| What does it hand out? | Around the frequencies that the station may listen to or read, samples. Anywhere else only power, as `hackrf_sweep` does | Samples of private communications must not even reach the station |
| Two radios with the same serial? | Neither is used. The answer says how to give one a new serial | Many are sold as `00000001`, and a guess could be wrong |
| How is it tuned? | 2.4 million samples per second | The fastest rate that these radios are known to keep up |
| How does it scan? | In steps of 2 MHz, of which the middle of 2.4 MHz is used, 8 ms each | The edges fold into each other |
| What is a sweep of a recipe? | One step measures as long as about 20 sweeps of a HackRF. So it makes one pass for every 20 sweeps, and at least one. The record has the number of passes | Otherwise a look at 200 MHz would take minutes, most of it for tuning |
| Which gain? | Recipes stay as they are. The program takes the step of the tuner that is closest to LNA plus VGA gain, and the record has what the tuner was set to | Every recipe works without being changed. An RTL-SDR has one gain, and no amplifier to switch |
| How do the decoders read it? | Its samples are turned into the form of a HackRF, 8 million a second, and then take the same way | One decoder of each kind, tested once |
| What about the rest of a live spectrum? | It is narrower: 1.8 MHz instead of 5 MHz | Nothing is shown where nothing was received |
| Television? | Not listed as something it can do | A channel is 6 MHz wide |

## What it cannot do

- Below 24 MHz and above 1766 MHz. Some tuners reach less, and then the scan fails and says so.
- Say that samples were lost on USB. The record then says that it is unknown.
- Correct its clock. A cheap one can be off by some 100 kHz at 1 GHz, so signals appear beside their place. A setting for
  that comes when somebody needs it.

## License

`librtlsdr` has the GPL, version 2 or later. It is used only by `aetherrf-rtl`, a program of its own that the station starts, and
never becomes part of the station's binary. The image already has `hackrf_sweep` and `rtl_433`, which have the GPL too.

## Schema

`0012_tuner_gain.sql`: the gain of a tuner on observations. `0011` belongs to another work package.
