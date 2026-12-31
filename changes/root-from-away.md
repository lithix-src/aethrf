# Root from away

## Added

- **Root**: an owner's login alone does everyday work, and what only an owner may do waits for a fingerprint, face or screen lock, for 15 minutes.
  Recovery codes help without the device. It is off until you turn it on. See [Root](../docs/ROOT.md).
- `task root:setup`, `root:phone`, `root:status` and `root:reset`, and Settings, **Root**.
- `/v1/root` and `/v1/admin/root`, for the page and for apps with a key of their own. New codes: `root_needed` and `too_many_attempts`.

## Changed

- Only while root is on: owners' logins get `403 root_needed` over the network until they unlock it. The emergency stop works without, its end does
  not. The link of `task ui` is then unlocked for 12 hours.

## Upgrading

- The journal gets a new format at the first start. An older version cannot open it afterwards.
- Programs that use an owner's login for more than everyday work stop doing so when you turn root on. Give them a login with `manage`, or one
  that does what they need.

## Handoff

The linter, all tests with the race detector and all 299 tests of the page passed on Linux x86-64. No radio and no real phone was connected.

- One earlier test failed first, the upgrade of an old journal in `r_ships_test.go`. The migration was wrong and not the test: it now makes its
  tables only if they are missing, like the others. The test is unchanged, and it and the 69 beside it passed afterwards.
- Scenario BY is new: `tests/scenario/by_root_test.go`, `by_root_devices_test.go` and `tests/ui/specs/root.spec.js`.
- `tests/contract/authority_test.go` got callers with root. It checks all that it did before.
- Migration `0023_root.sql`, and the module `github.com/go-webauthn/webauthn`, version 0.18.2.

### Not verified

- A real fingerprint reader, a real phone, and Tailscale's address with a passkey.
- The key of an app, except with `openssl` and Go's own signatures.

### Open edge cases

- The screen lock opens root as well as the finger.
- Sessions are in memory, so a restart of the station locks everybody.
