# Ask your phone, and find it when it is lost

## Added

- An owner can ask a phone of their own to look again, to open something, or to ask its person a question, and find it when it is lost. The person at the phone turns each of
  these on, and root [trusts](../docs/PHONE_REQUESTS.md) the phone. It is under **Settings, Devices**, and no app answers yet.
- The local agent asks an owner's phone while it answers that owner, for example “Which networks are around my phone now?”.
- `GET /v1/me/device/requests`, `POST /v1/me/device/requests/{request_id}` and `PUT /v1/me/device/last-place` for an app, and `offers` in `PUT /v1/me/device`. Its answer has `name` and `trusted`.
- `/v1/device-logins/{client_id}/requests`, `/v1/admin/device-logins/{client_id}/trust` and `/v1/admin/device-logins/{client_id}/find` for owners. The events are `client.trusted` and
  `client.searched`, and never have a place.

## Upgrading

- The journal gets a new format at the first start. An older version cannot open it afterwards.

## Handoff

The linter, all tests with the race detector and all 314 tests of the page passed on Linux x86-64, together with v0.2.0-beta.1. No radio and no real phone was connected.

- Scenario CC is new: `tests/scenario/cc_phones_test.go`, `cc_find_test.go`, `cc_agent_test.go` and `tests/ui/specs/phoneasks.spec.js`. Migration `0025_trusted_devices.sql`.
- `tests/contract/authority_test.go` and `tests/docs/outputs_test.go` got the new operations. Both check all that they did before.

### Not verified

- An app that answers, a real phone, and a real model that uses `ask_phone`.

### Open edge cases

- The exact place of a phone is in a file that only the station can read, and not encrypted against somebody who controls the station's computer.
