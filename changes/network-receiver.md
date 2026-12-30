# A receiver on another computer

## Added

- **An RTL-SDR on another computer of your home network**, such as a Raspberry Pi near the antenna. It runs `rtl_tcp` there, and an owner adds its
  address under **Settings, Radios**. It scans, plays and reads like an RTL-SDR on this computer. See
  [On another computer](../docs/RECEIVERS.md#on-another-computer).
- Several FM stations that lie close together play at once from it, as from an RTL-SDR here. Its name and address never go into a search on the
  internet.
- The kind `rtl_tcp` in `PUT /v1/admin/receivers/{id}`, with `address` in place of `serial`. Only an owner can add one, and only in a private network.
- The reasons `source_unreachable`, `address_not_private` and `network_too_slow` when the network fails. The other radios go on.

## Upgrading

- Records of such a radio have no `hardware_serial`, because nobody can check which radio it is. Clients that expect one have to allow for its absence.
- The journal keeps its format.

## Handoff

Lint, `go vet`, all Go tests with the race detector (440 of them in `tests/scenario`), and the page tests (175 passed) passed on Linux x86-64, 2026-12-30. One
document sample in `docs/OUTPUTS.md` failed once, because `head` closed the pipe before `grep` had finished. It now uses `grep -m 1`, and passed. The
container image was built, and the program's own tests passed in it. No radio was connected. No earlier contract or scenario test changed.

One check changed: `tests/arch` lets only `internal/models` connect to the outside. `internal/receiver/hackrf/remote.go` may now look up the name that
the owner gave, and still connects nowhere itself.

### Not verified

- **A real `rtl_tcp` with a real RTL-SDR.** Every test uses made-up radios, or our program with a made-up server on the same computer. How it works over
  Wi-Fi, how exactly the test mode shows the delay, and how much a small computer can send are not known.

### Open edge cases

- If somebody plugs another radio in there, the station does not notice.
- Servers that ignore the test mode of `rtl_tcp` cannot be used.
- A tuner that does not reach a frequency says so only on the other computer. The scan then shows only noise there.
