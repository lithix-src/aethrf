# Where other people are

## Added

- **Other people** on the Map: pick someone from your phone's contacts or type a name, and send them a link from your own messages. They
  read who asks, share their location if they agree, and stop when they like. Until then they are on the map with distance and direction.
  See [See where other people are](../docs/PEOPLE.md).
- `task phone:links` gives the page behind such links, and nothing else of the station, a public address over Tailscale Funnel. The station
  answers there only while a link is in use. `task phone:links-off` ends it, and so does `task phone:off`.
- The local agent answers “where is Ana?” for people who share it, if you shared where we are.
- `GET /v1/people`, `POST` and `DELETE` under `/v1/admin/people`, and `kind=contacts` in `GET /v1/place/around` and
  `aetherrf_read_surroundings`. The events `people.asked`, `people.agreed` and `people.ended`, which say neither who nor where.
- The settings `network.guest_listen` and `network.guest_address`. Without them nothing is open.

## Handoff

The linter, all tests with the race detector and the tests of the page passed on Linux x86-64. No radio was connected, no phone was real, and
every location in them is made up or a public landmark.

- Scenario BT is new: `tests/scenario/bt_people_test.go`, `tests/ui/specs/people.spec.js`, and `tests/phone/links_test.go` for the command.
- Earlier tests that got more to check, and lost nothing: `tests/contract/authority_test.go`, `tests/docs/outputs_test.go`,
  `tests/docs/samples_test.go` and `internal/config/devices_test.go`.
- The journal has no new format.

### Not verified

- A real phone: its contacts, its messages with the text filled in, and how often it shares.
- Tailscale Funnel, and a phone that comes over the internet.

### Open edge cases

- A page shares only while it is in sight. An app of our own would be needed for more, and none is planned.
- While no link is in use, Tailscale's address still answers with an error of its own.
- All links together may ask 20 times in a second. Someone who knows the address could use that up while a link is in use.
