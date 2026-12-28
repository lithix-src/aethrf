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

Only pictures come out of these two frequencies. Sound there, and all other amateur radio, stays closed.

## Upgrading

- The journal gets a new table at the first start. Run `task station:backup` first.
- `task up`, not only a restart: the program that receives is a new one. An older one refuses these frequencies.

## Handoff

@@HANDOFF@@
