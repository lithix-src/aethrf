# Voice from the page

## Changed

- **Turn voice on and off in the page**, under Settings, Voice, also from a phone. No terminal is needed any more. The station downloads the voices itself, about
  500 MB once, and shows how far it is and what went wrong. A download that breaks off goes on where it was. See [Talk with the station](../docs/VOICE.md#turn-it-on).
- The part that hears and speaks now comes with every start and update of the station, from the same image. It still has no network. While voice is off it
  sleeps and needs about 3 MB of memory.
- Programs have the same with `PUT /v1/admin/voice`, for owners only, and `GET /v1/voice` has `can_switch`, `download` and the states `downloading` and
  `starting`. The event is `voice.changed`.
- `task voice:on` and `task voice:off` do what the button does, and `task voice:status` is new.

## Upgrading

- `task update` or the installer is enough. If voice was on, it stays on, and the voices are downloaded once more, because they were in an image of their own before.
  The image is about 45 MB larger.
- Afterwards, `docker image rm aetherrf-speech:local` frees the 1.3 GB of that old image. `compose.voice.yaml` in your `.env` may stay or go.

## Handoff

All tests with the race detector, lint and all 232 browser tests passed on Linux x86-64. No radio was connected. The new part of the image was built, and both containers ran
with Docker 29, in simulation: an owner turned voice on, 504 MB came from GitHub through a tunnel of the test computer, the station said a name to itself 22 times and
understood it 21 times, and turning it off gave the memory back (655 MB on, 3 MB off). The programs for the radio were left out of that image, because nothing in them changed.

- `tests/voice` changed: the script that wrote `.env` for `task voice:on` is gone, and its test with it. The check that the container is closed now reads `compose.yaml`.
- `compose.voice.yaml` only says that speech is on at first. It stays for an `.env` that names it.

### Not verified

- A download on a computer of a person, over a slow or broken line. Breaks were tested with made-up ones.
- Rancher Desktop on Windows, and ARM64.
