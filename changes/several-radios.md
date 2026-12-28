# Several radios

## Added

- **Several HackRFs on one station**, which work at the same time, each with its own antenna, faults and timeline. Add one under
  **Settings, Radios**. A scan uses the first free one, or the one that you choose. Every record says which radio made it. See
  [Use several radios](../docs/RECEIVERS.md).
- `GET /v1/receivers`, `GET /v1/admin/receivers/connected`, and `PUT` and `DELETE /v1/admin/receivers/{id}`. `receiver_id` in scans and
  duties, and as a filter for records, spectra, coverage, estimates and the finder.
- `receivers` in `aetherrf_get_status`, and `receiver_id` in the tools that scan, estimate, read and schedule.
- Simulation has a second made-up radio to add.
- `task usb:share` and `task usb:attach` take a port, such as `-- 1-6`, for [more than one HackRF](../docs/WINDOWS_WSL.md#more-than-one-hackrf).
- **Settings, Radios** also names RTL-SDR, Airspy and SDRplay receivers that are plugged in, and says that it cannot use them yet.

## Upgrading

- The journal gets a new format at the first start. Run `task station:backup` first. An older version cannot open it afterwards.
- With one HackRF nothing else changes, and nothing has to be set up. All earlier records belong to `main`, the first radio.
- The events `receiver.fault`, `receiver.recovered` and `antenna.changed` now carry `receiver_id`, and there are two new ones,
  `receiver.registered` and `receiver.removed`.

## Handoff

Lint, `go vet`, all Go tests and scenarios with the race detector, the document samples and all 109 page tests passed on Linux
x86-64, 2026-12-28. No radio was connected. No earlier test changed. The journal now leaves out a column that a migration
adds if it is there already, because an earlier test runs migrations twice.

### Not verified

- **Two real HackRFs.** Every test uses made-up radios, or the real HackRF programs with a stand-in for the library. Whether two boards
  keep up on one computer, on one hub, or through usbipd and WSL is not known.
- The list of radios that are plugged in, on a real computer and in the container on WSL.

### Open edge cases

- The page watches one live view at a time. A second one that nobody watches ends after 20 s.
- Duties in the configuration file cannot name a radio.
- A search for an owner's remote uses the first free radio.
