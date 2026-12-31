# Links that nobody else can use

## Added

- **Add a device** on the Map, under Sources: a code to scan gives an app or a program a login that can only report, also view, or also control. See
  [Add a device](../docs/MESH.md#add-a-device).
- Codes that work once: `one_time` in `POST /v1/admin/clients`, and `POST /v1/me/secret`, with which a device sets a secret that it made
  itself. See [Connecting clients](../docs/CLIENTS.md#a-code-that-works-once).

- `task phone:app` prints a code for the Android app, with a login that can report and view and is no owner's.
- `POST /v1/me/revoke`: a client ends its own login.

## Changed

- The code of `task phone:link`, `task phone:tailscale` and `task phone:direct` works once, for 15 minutes. A picture of it is worth nothing
  afterwards. Phones that are signed in stay so.
- Revoking a login also deletes what it reported as a [source](../docs/MESH.md#how-it-is-protected).
- A login can send 60 reports a minute, and 1000 at once. More are refused with `429 too_many_reports`. A login that can only report is one
  source.

## Upgrading

- The journal gets a new format at the first start. An older version cannot open it afterwards.
- The Android app as it is today takes the code of `task phone:app`, and no longer that of `task phone:link`.
- To sign in the same phone in two browsers, make a code for each.

## Handoff

The linter, all tests with the race detector and all 294 tests of the page passed on Linux x86-64. No radio and no real phone was connected.
The Android app's own tests of joining and reporting, at its commit 5d3a72b, passed against the test station of this change.

- Scenario BX is new: `tests/scenario/bx_secure_mesh_test.go` and `tests/ui/specs/adddevice.spec.js`.
- `tests/contract/authority_test.go` got one more caller, a one-time code, and one more operation. It checks all that it did before, and
  asks each caller to end its own login last.
- Migration `0022_one_time_codes.sql`.

### Not verified

- The Android app on a phone with the code of `task phone:app`.
- A real phone with a one-time code, and an app that scans one.
- Nobody attacked a running station. The links were checked by [reading the code](../docs/plans/WP23_SECURE.md#what-was-found).

### Open edge cases

- `rtl_tcp` on another computer is still without encryption and login.
- Whoever scans a code before its owner has the login. The owner's device then says so.
- All scenarios with the race detector took 22 minutes on a cloud computer with 4 processors, more than the 10 that `go test` allows without `-timeout`.
- The samples in `tests/docs` failed once, because the test station picked the same free port twice. They passed when run again.
