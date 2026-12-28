# Watch television

## Added

- **[Television](../docs/TELEVISION.md)** with picture and sound, live on the page and as recordings that you can watch again and
  save as MP4. Press **Watch** beside a channel. It takes a HackRF, and reads what American stations send in ATSC 1.0.
- The programs of a channel with the names and numbers that a television shows. Each can be chosen.
- The class `broadcast_tv`, `tune.program`, `television` and `videos` in an observation, `GET /v1/videos/{id}/file`, `holds=video`,
  and live messages of the type `video`. A frequency says whether it can be watched here, and if not, why.
- For agents: the same in `aetherrf_read_observations`, the visual `video` in `aetherrf_show_visual`, which opens the player for a
  person, and the method `watch-television`.
- The [local agent](../docs/DISCUSS.md#play-watch-stop-open) opens the player when you ask for it: “watch channel 25”, “record channel 25”,
  “play the last TV recording”. An action then has `player: video`.
- `video` in the [list of outputs](../docs/OUTPUTS.md#video), revision 3, with the new form `video`.
- Limits for the age and size of recorded television, `retention.video` and `retention.video_max_bytes`: 30 days and 10 GB.

## Changed

- “Play the last recording” opens the newest one, whether it is sound or television.
- The container holds a small FFmpeg. The first `task up` builds it, which takes about a minute longer.
- The method for listing FM stations no longer says that the station cannot read their text.

## Fixed

- A sign-in link opened on a page that was signed in already could close a question that the page had just asked.

## Upgrading

- The journal gets new tables at the first start. Run `task station:backup` first.
- `task up`, not only a restart: without the new container the page says that no radio can do it.
- To limit recordings differently, add the two settings to `config/station.yaml`, or use Settings.

## Handoff

[Plan](../docs/plans/WP15.md). On Linux x86-64 with four cores, 2026-12-28, with no radio connected, after joining it with station text, the
list of outputs and the local agent that uses the page: lint has no findings, all
Go tests pass with the race detector, all samples in the documents work, the example configuration is valid, and all 140
browser tests pass. The scenarios ran in two halves, because all at once took longer than the limit of the machine.

- The whole chain ran too: samples of a made-up channel, 20 dB above the noise with two echoes and a clock that is 12
  millionths wrong, at the speed of a radio, through the station and the small FFmpeg to the video in Chromium, live and
  recorded. 1.2 % of the packets were damaged, where the 6 seconds of samples started over. The first piece came after 3 s.
- Scenario AT has its tests in `tests/scenario/at_television_test.go` and `tests/ui/specs/television.spec.js`. The decoder has its own
  in `internal/atsc`. `task code:video` tests with a real FFmpeg.
- Three earlier tests changed. Two count one more thing: the processes and abilities in
  scenario W, and the limits in Settings, where there are 8 instead of 6. The one of scenario Z follows the new method with television.
- The scenario of the outputs, BA, now knows the form `video` beside text, picture, sound and list.
- How a real model answers “watch channel 25” was not tried. The station opens the player by the words, before the model answers.

### Not verified

- **A real television channel.** Everything was tried with made-up signals only. How strong a real one has to be, and whether
  the antenna is good enough, is not known.
- The container image was not built here, because there is no Docker. Its FFmpeg was built with the same script, from the
  source of Ubuntu 24.04 and of a newer version.
- Safari, and a real phone. A computer slower than four cores.

### Open edge cases

- Subtitles, surround sound and other languages are left out. The picture has at most 720 lines.
- A recording starts one or two seconds after the button was pressed, with the next whole picture.
- ATSC 3.0 looks like “nothing received”. The page says that this is one of the reasons.
