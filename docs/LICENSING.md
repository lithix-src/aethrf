# License

What you may do with AetherRF, what to do if you change it, and which parts belong to others. Back to the [README](../README.md).
This page explains. The [license](../LICENSE) itself is what counts.

Copyright (C) 2026 Makeintellex, LLC

AetherRF is under the GNU Affero General Public License, version 3 only (`AGPL-3.0-only`).

| You want to | You may | You have to |
| --- | --- | --- |
| Run a station, at home or at work | Yes | Nothing |
| Change it and use it alone | Yes | Nothing. You need not show the changes to anyone |
| Let your own program use the API or the MCP tools | Yes, whatever the license of that program | Nothing |
| Pass it on, changed or not, also for money | Yes | Keep the license and the notices, and give the source under the same license |
| Let others use a changed station over a network | Yes | [Offer them the source of your version](#if-you-change-it) |
| Put parts of its code into a program of your own | Yes | Put that program under this license when you pass it on or let others use it over a network |

There is no warranty.

## If you change it

Section 13 of the license asks that everyone who uses a changed version over a network is offered its source. The page has a link to the
source at the bottom of every screen, and on the sign-in page.

1. Publish your version, for example as a fork.
2. Put its address in [`internal/ui/static/js/lib/source.js`](../internal/ui/static/js/lib/source.js), and in the label
   `org.opencontainers.image.source` of the [`Dockerfile`](../Dockerfile).
3. Keep the copyright line, and add one of your own for your changes.
4. Build it with `task up`, and open the link at the bottom of the page.

If others use your version only through the API or MCP, they do not see the page. Tell them the address where you give them their login.

## Copies from before

From 2026-12-28 until this change, the files on `main` were under the Apache License 2.0. Whoever got a copy then may go on using that
copy under those terms. They do not cover what was added later. Files from before 2026-12-28, with the versions up to
`v0.1.0-beta.2`, came without a license.

## What is not ours

These parts keep their own licenses. All of them allow being used together with the AGPL 3.0.

| Part | Where it is | License |
| --- | --- | --- |
| Inter, JetBrains Mono, Space Grotesk | [Fonts of the page](../internal/ui/static/fonts), with their licenses beside them | SIL Open Font License 1.1 |
| Natural Earth | [The map](MAP.md) | Public domain |
| Names of the counties, from the Census Bureau by way of us-atlas | `internal/same/areas.txt` | Public domain, and ISC for us-atlas |
| Go modules | In the program `aetherrf` | MIT, BSD, Apache 2.0, and the public domain for SQLite |
| `libhackrf` | Used by `aetherrf-rx` | BSD |
| `librtlsdr`, FFTW | Used by `aetherrf-rtl` | GPL, version 2 or later. We use them under version 3, which may be combined with the AGPL 3.0 |
| `hackrf_info`, `hackrf_sweep`, `rtl_433`, FFmpeg with x264 | Programs of their own in the image, which the station only starts | GPL, version 2 or later |
| sherpa-onnx, ONNX Runtime | In the image, for [the program that hears and speaks](VOICE.md#what-it-is-made-of) | Apache 2.0, MIT |
| Moonshine, Kokoro, Piper's voice “ljspeech” | Its models, which the station downloads once you turn voice on. They are not in the image | MIT, Apache 2.0, and recordings in the public domain |
| A list of English words and their sounds, for “ljspeech” only | Downloaded with them | States none. [Probably the GPL, version 3 or later, in part](VOICE.md#the-list-of-words) |

Nobody distributes a built program or image of AetherRF today: your computer builds them. If you pass one on, the notices of
these parts have to go with it, and the source of those under the GPL. This lists the Go modules in a program, each of which
has a file `LICENSE`:

```sh
go version -m aetherrf
```
