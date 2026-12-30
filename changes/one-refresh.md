# One refresh for everything that arrives here

## Added

- **Refresh**, at the top of Station and Live, looks again at television, FM, weather radio, aircraft, ships, sensors and everything else that
  can be received where the station is. It takes about 3 minutes, and makes way at once if someone wants to watch, listen or scan.
- The station does the same by itself every 30 minutes while the radio is free. How often is a setting on the page, or `refresh.every`.
- What is new, or much busier than usual, comes first with its numbers and what can be done with it.
- **We are somewhere else now** starts the lists afresh after a move, without telling the station where it is.
- `GET`, `POST` and `DELETE /v1/refresh`, `PUT /v1/admin/refresh`, and the agents' tools `aetherrf_read_refresh` and `aetherrf_refresh`.
  See [Refresh](../docs/REFRESH.md).

## Changed

- The lists of channels have no **Look now** and **Look every 30 minutes** of their own any more. Refresh does both. Schedules that the latter added stay.

## Upgrading

- The station now looks by itself, about 3 minutes in every 30, and stores about 5 MB a day for it. `refresh.every: 0s`, or **Never** on the page, turns it off.
- Schedules for `find-television-…`, `find-fm-radio` and `find-weather-radio` that you added with **Look every 30 minutes** are not needed any more. Remove them under Recipes.
- The journal gets a new format at the first start. An older version cannot open it afterwards.

## Handoff

HANDOFF_TEXT
