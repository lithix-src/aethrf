# Restart a HackRF without unplugging it

## Added

- **Restart HackRF** under Settings, Radios, for a HackRF that receives only noise. The page says whether it came back. Over the
  API it is `POST /v1/admin/receivers/{receiver_id}/restart`, for owners and logins with `manage`. See
  [Restart a HackRF](../docs/RECEIVERS.md#restart-a-hackrf).

## Handoff

Scenario BK. No earlier test changed. No radio was connected.

### Not verified

- A real restart: how long the board is away, and whether usbipd attaches it to WSL again by itself.
- Whether a restart brings back a signal that was lost, as unplugging did on 2026-12-30.
