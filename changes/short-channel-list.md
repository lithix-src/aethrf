# A short list of channels that stays current

## Added

- **Channels that arrive here**: `GET /v1/channels`, and `aetherrf_list_channels` for agents, list the television channels, FM stations and
  weather channels that can be watched or heard where the station is now. The most useful come first, with how fresh that is. See
  [Channels](../docs/CHANNELS.md).
- **Look now** on the Live page scans for them once, and **Look every 30 minutes** adds that to the schedule, for a station that moves.
- An owner or a login with `manage` can **keep** a channel in the list and give it a name.

## Changed

- The Live page shows at most 8 buttons of each type, only for channels that arrive or are kept. The seven fixed weather buttons are gone.
  Everything else goes into the field beside **Watch** and **Listen**. Television comes first.
- A channel leaves the list after three looks without it. Before, it stayed for two weeks.
- The demo also makes up three television channels, so that they can be found and watched there.

## Upgrading

- The journal gets a new format at the first start. An older version of the station cannot open it then.
- Press **Look now** once for television and once for weather radio.

## Handoff

All tests with the race detector, lint, the documents' samples, the page tests in a browser and the container build passed on Linux x86-64.
No radio was connected. The race detector ran before the names of television programs were added and before the new first page and voice were
merged. After that everything but the race detector ran again, except the packages that this change does not touch.

Page tests that pressed a fixed weather button, or read the old heading, now type the frequency, or read the new one. The test of the live view of a television
band waits until the offer is drawn: it already failed now and then before this change.

### Not verified

- Nothing was tried with a radio. The levels from which a channel counts are from made-up spectra and one evening of real television scans.
- A station that really moves was never tried.

### Open edge cases

- A strong channel in the newer format ATSC 3.0 looks like any other. After one try it is listed apart for 6 hours, and then offered again.
- Names of FM stations are what they call themselves. Nobody checks them.
