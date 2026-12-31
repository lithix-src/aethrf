# One list of your devices

## Added

- **Settings, Devices**: every phone, browser and receiver with a login, with what it may do, what it says about itself and when it last reported. Ask one to report less, or
  end a lost one with its key, root and reports. See [Your devices](../docs/DEVICES.md).
- **Connect a phone** in the menu makes the code for the Android app, to scan or to paste.
- `PUT /v1/me/device`, with which an app or program says what it is and learns what is asked of it, `GET /v1/admin/device-logins`, and
  `PUT /v1/admin/device-logins/{client_id}/asked`. The event is `client.asked`.
- The page does the same while it takes part as a source, and says so when an owner asked it for less.

## Fixed

- On the map, under Sources, the reason why something did not work stays in sight. It was gone after a moment, and a report that failed was called “Reported”.
- [Root](../docs/ROOT.md) said that a used question answers `403`. It is `409 invalid_state`, as before.

## Upgrading

- The journal gets a new format at the first start. An older version cannot open it afterwards.

## Handoff

The linter, all tests with the race detector and all tests of the page passed on Linux x86-64. After that `main` was merged, and the linter, the contract and the scenarios
of devices, root and the mesh were run again. No radio and no real phone was connected.

- Scenario CB is new: `tests/scenario/cb_devices_test.go` and `tests/ui/specs/devicelist.spec.js`.
- `tests/contract/authority_test.go` got one more operation, and `tests/ui/specs/fit.spec.js` one more page. Both check all that they did before.
- Migration `0024_devices.sql`.
- [What an app and the station will say to each other](../docs/plans/WP24_REQUESTS.md) about looking again and finding a phone is a draft, and nothing of it is built.

### Not verified

- An app that uses `PUT /v1/me/device`, and a real phone.

### Open edge cases

- Asking for less is a request. The station takes what a device reports in spite of it.
- A browser is told only while it takes part as a source.
