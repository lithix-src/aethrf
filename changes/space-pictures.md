# Pictures from the space station

## Added

- **[Pictures that the International Space Station sends](../docs/PICTURES.md)** on a few announced days a year, on 437.55 and 145.8 MHz. They
  appear line by line on the page, stay in the record, and can be saved. The next days are announced for December 31, 2026 to
  January 7, 2027. It takes a HackRF, a pass, and an antenna with much sky.
- The finder has an entry for each frequency, with a recipe that looks for 10 minutes, `find-pictures-437` and `find-pictures-145`.
- The class `iss_sstv`, `pictures` in an observation, `GET /v1/pictures/{id}/file`, `holds=pictures`, live messages of the type
  `picture`, and the ability `receive_pictures` of a frequency.
- For agents: the same in `aetherrf_read_observations`, the visual `pictures` in `aetherrf_show_visual`, the kind
  `space-station-pictures` and the method `receive-space-pictures`.
- `pictures` in the [list of outputs](../docs/OUTPUTS.md#pictures), revision 4.
- The [local agent](../docs/DISCUSS.md#play-watch-stop-open) opens the live view when you ask it to look for pictures from the space
  station. An action then has `kind: pictures`.

Only pictures come out of these two frequencies. Sound there, and all other amateur radio, stays closed.

## Upgrading

- The journal gets a new table at the first start. Run `task station:backup` first.
- `task up`, not only a restart: the program that receives is a new one. An older one refuses these frequencies.

## Handoff

[Plan](../docs/plans/WP15.md#part-3-how). On Linux x86-64 with four cores, 2026-12-28, with no radio connected: lint has no findings, all Go
tests pass with the race detector, all samples in the documents work, and all 145 browser tests pass. The scenarios ran in two
halves, because all at once took longer than the limit of the machine.

- Scenario AU has its tests in `tests/scenario/au_space_pictures_test.go` and `tests/ui/specs/pictures.spec.js`. The decoder has its
  own, from samples as the antenna gives them to the picture, with noise and with the shift in frequency of a pass.
- `aetherrf-rx -u iss` was tested against the stand-in for `libhackrf`. It opens these two frequencies and nothing else.
- Earlier tests changed. Scenario W counts one more process and one more ability. Scenario Z also follows the new method, and
  waits 5 minutes longer for it.

### Not verified

- **A real picture from the space station.** Everything was tried with made-up signals only. How high the station has to
  climb with a simple antenna is not known. December 31, 2026 to January 7, 2027 is the first chance.
- The container image was not built here, because there is no Docker.
- Safari, and a real phone. How a real model answers “look for pictures from the space station”.

### Open edge cases

- The station does not know when the space station passes. A person has to look it up.
- Robot 36, PD 120 and PD 180 are read. Another format gives no picture, and the record then says that none came.
