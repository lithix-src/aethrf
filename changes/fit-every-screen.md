# Fit every screen, and use the station from a phone

## Added

- **Use the station from a phone**, at home and away. `task phone:tailscale` leads your devices in Tailscale to it, and
  `task phone:direct` opens an encrypted port for home Wi-Fi or a VPN of your router. Each works by itself, and both are off until
  you turn one on. `task phone:link` prints a code that signs a phone in. See [Use the station from a phone](../docs/PHONE.md).
- **Settings, Phone** shows which way is on, its addresses and the fingerprint of the certificate.
- **Show in the visuals**: a source of an answer about a record, a recipe or a frequency can be drawn in the spectrum and the waterfall. See
  [Ask the local agent](../docs/DISCUSS.md#on-the-page).
- Settings `network.addresses`, `network.direct_listen` and `network.direct_names`, each with a variable, and the same facts in
  `GET /v1/admin/configuration`.

## Changed

- **Every page fits every screen from 360 pixels.** On a narrow one, **Menu** opens the list of screens, tables become blocks, and
  buttons are large enough for a finger. Before, a phone hid Records, Agents and Settings.
- **The Models page takes one screen instead of two and a half.** Each model is one line, and a click on it shows the rest. A long
  list shows the first 6. The explanations are folded.
- **Records** shows 25 at a time, and 12 on a phone. **Show older** gets the next ones.

- **Ask the local agent** is a window of one size below the spectrum and the waterfall, and scrolls inside.

## Fixed

- A long answer or source made the page grow, and a very long word made it wider than the window.
- After choosing another recipe on the Station screen, **Go live** still started the first one.

## Upgrading

- Nothing to do. No port opens by itself. If you use a copy of `compose.network.yaml` of your own, add the `AETHERRF_ADDRESSES` line.

## Handoff

`task check` passed on Linux x86-64: lint with 0 issues, and all tests with the race detector. `task ui:test` passed with 103 tests.
No radio was connected.

- Scenario AF has its tests in `tests/scenario/ac_phone_test.go` and `tests/ui/specs/fit.spec.js`. No existing test was changed.
- With four models, Models went from 2.4 to 1.1 screens on a computer and from 4.4 to 1.8 on a phone, measured with the test station.

### Not verified

- An answer that changes the visuals by itself. The page does it when a turn has `show`, which the station does not send yet. The tests add it.
- A real phone: its camera, browser, certificate warning and sound.
- Tailscale itself. The commands were run against a stand-in, written after its documentation.
- Windows: finding the address through PowerShell, the firewall rule, and Rancher Desktop passing port 8443 on.
- A VPN of a router.

### Open edge cases

- With Docker the station often sees the container engine's address and not the sender's. Then it cannot refuse a sender on the
  internet, so not forwarding the port is what protects it.
