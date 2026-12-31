# A radio on another computer that only your station can use

## Added

- **`aetherrf share-radio`**, which runs beside `rtl_tcp` on the other computer. It encrypts the link and lets in only who has its key. See
  [On another computer](../docs/RECEIVERS.md#on-another-computer).
- A field for the key under **Settings, Radios, On another computer**, and **Protect this link** for a radio that was added without one. The page says of
  each whether it is protected.
- `key` in `PUT /v1/admin/receivers/{id}`, which no answer repeats, and `protected` in every receiver of the kind `rtl_tcp`.
- The reason `source_not_trusted`, if something else answers at the address of a radio with a key. The station then sends nothing and does not go on.

## Upgrading

- Nothing has to change. A radio without a key works as before. The journal keeps its format.

## Handoff

On Linux x86-64, all Go tests with the race detector, the lint, all 296 page tests, and the test of `aetherrf-rtl` against a made-up `rtl_tcp` passed. No radio
was connected. `task` itself was not there, so its parts ran one by one.

`tests/arch` has one more exception: `internal/radiolink` may connect to the other computer. No other earlier test was weakened.

### Not verified

- A real `rtl_tcp`, a real RTL-SDR, and two real computers with a network between them.
- `share-radio` on Windows or macOS.

### Open edge cases

- Without `-a`, `rtl_tcp` listens only on its own computer, and `share-radio` reaches it only there. If somebody starts it with another address, it is open there
  as before.
