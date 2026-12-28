# Methods: read messages

Back to [all methods](../METHODS.md) or the [README](../../README.md). This page is
written by `task docs:bands` from `internal/library/methods`, the same files that `GET /v1/library` and the
agents' tool `aetherrf_read_library` use. Do not edit it here.

## Read which aircraft are near

Someone asks what is flying, where an aircraft is, or whether aircraft can be received. ID: `read-aircraft`.

- **Needs:** A straight line of sight to the sky, so a window or outside. At 1090 MHz a short antenna fits.
- **Time:** 30 seconds show whoever is in range, because each aircraft sends several times a second. Three readings a few minutes apart show the traffic.
- **Recipes:** `find-aircraft-messages`

1. Look for a reading that is new enough. Aircraft move about 8 miles a minute, so for “now” that is a few minutes.<br>`aetherrf_read_observations` with `{"holds":"aircraft","limit":3}`
2. If none is, read the messages once.<br>`aetherrf_submit_scan` with `{"profile_id":"find-aircraft-messages","start_within_seconds":300}`
3. Wait for it. Repeat while the state is queued, running or stopping. If it ends without observation_id, reason says why, and nothing was read.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan
4. Read the whole record. Start with its highlights, then go through every sender in it.<br>`aetherrf_read_observations`; `observation_id`: observation_id of the finished job

**Complete when:** You went through all of decoded.count, and mentioned decoded.heard_once. An aircraft without a position needs another reading, because a position takes two matching messages within 10 seconds.

| You see | It means | Then |
| --- | --- | --- |
| decoded.count is above 0 | These aircraft were heard. Each value is the last one that it sent, and an absent one was not received. | Give the callsign, height and position with position_at. It has moved since. |
| decoded.heard_once is high and decoded.count is low | The signal is weak, so most messages are damaged on the way. | Read again. Then advise a better place for the antenna. |
| decoded.count is 0 | None was heard with this antenna at this place. It does not mean that none was there. | Read once more in a few minutes. Still none, use check-reception, and at night expect fewer aircraft. |
| A highlight says that samples were lost | The computer or USB was too slow, so messages are missing. | Say so. A longer reading does not repair it. |

- **Cannot tell:** How many aircraft were there and not heard, who is on board, and why they fly there. Heights are by air pressure, and not above the ground.
- **Tried with a radio:** yes. Aircraft with callsigns and positions were read with a HackRF One on 2026-12-27. How many were missed is not known.
- **See also:** `check-reception`, `adjust-the-gain`

## Read which ships are near

Someone asks about ships, boats, ferries or buoys, or whether AIS can be received. ID: `read-ships`.

- **Needs:** Height, and a clear view of the water. From a window the range is often only a few kilometers.
- **Time:** 2 minutes for each reading. Five in a row, because ships at anchor report every 3 minutes, and names come every 6.
- **Recipes:** `find-ship-messages`

1. Look for readings of the last hour, and take the ships of all of them together.<br>`aetherrf_read_observations` with `{"holds":"ships","limit":10}`
2. If there are none, read the messages for 2 minutes.<br>`aetherrf_submit_scan` with `{"profile_id":"find-ship-messages","start_within_seconds":600}`
3. Wait for it. Repeat while the state is queued, running or stopping. If it ends without observation_id, reason says why, and nothing was read.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan
4. Read the whole record. Start with its highlights, then go through every sender in it.<br>`aetherrf_read_observations`; `observation_id`: observation_id of the finished job
5. Names are missing, or nothing was heard? Repeat steps 2 to 4 until there are five readings, if your scans allow it. Join them by mmsi, and keep the newest value of each.

**Complete when:** Five readings are joined, or every ship has a name and a position. Say how long you listened in all.

| You see | It means | Then |
| --- | --- | --- |
| decoded.count is above 0 | These ships were heard. Names, status and destination are typed in by the crew, and are often out of date. | Give name or mmsi, kind, speed, and position with position_at. Say that the ship reports it. |
| Ships without a name | Their name did not come up while you listened. That is normal in the first 6 minutes. | Read again, and join by mmsi. |
| decoded.count is 0 after five readings | No ship was heard here within 10 minutes. It does not mean that none was there. | Use check-reception. If weather radio at 162 MHz arrives well, antenna and receiver work this close to the ships' frequencies, and distance or hills are the likely limit. |
| kind: emergency_device | A beacon, or much more often a test of one. | Say that it was heard, and when. Never say that someone is in danger. Whoever believes so calls the coast guard. |

- **Cannot tell:** Which ships were out of reach, and whether what a ship says is true. Text for one ship and safety texts are never read.
- **Tried with a radio:** no. Readings ran with a HackRF One and no ship has been heard yet, so 32 and 30 dB of gain are only a starting point.
- **See also:** `check-reception`, `adjust-the-gain`

## Read wireless sensors, and which remotes were pressed

Someone asks about thermometers, weather stations, tires, doors, alarm sensors, meters, car keys or garage remotes. ID: `read-sensors`.

- **Needs:** To be close, within some 50 meters of a sensor and 20 of a remote. A simple antenna is enough.
- **Time:** 2 minutes for each frequency. Sensors send about every minute, alarm sensors about every hour, and remotes only when pressed.
- **Recipes:** `find-devices-433`, `find-devices-315`, `find-devices-915`, `find-devices-345`, `find-devices-319`, `find-devices-390`

1. Look for readings that are new enough. For a thermometer the last hour often answers the question.<br>`aetherrf_read_observations` with `{"holds":"devices","limit":10}`
2. Read one frequency. Weather stations and most sensors in homes are at 433.92 MHz. For American car keys and tires take find-devices-315, for meters 915, for alarm systems 345 and 319, and for garage remotes 315 and 390.<br>`aetherrf_submit_scan` with `{"profile_id":"find-devices-433","start_within_seconds":600}`
3. Wait for it. Repeat while the state is queued, running or stopping. If it ends without observation_id, reason says why, and nothing was read.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan
4. Read the whole record. Start with its highlights, then go through every sender in it.<br>`aetherrf_read_observations`; `observation_id`: observation_id of the finished job
5. Still open? Repeat with the next frequency that fits. What was heard on one says nothing about another.

**Complete when:** Each frequency that fits the question was read once, or twice if it was empty. For a remote, ask the person to press it several times while the job runs.

| You see | It means | Then |
| --- | --- | --- |
| group: sensor | A sensor, with its values and units. With checked true a checksum was right. | Give the values with last_heard_at. Without a checksum, say that they are less certain. |
| group: remote | Somebody pressed it. Its code is never shown, and withheld says why. | Give the kind, the button and the time. Do not ask for the code, or guess whose it is. |
| group: other | It could not be placed, and may be a remote. Its model is only a guess. | Count it, and call it unrecognized. |
| decoded.count is 0 | Nothing was heard on this frequency in these 2 minutes. | Read once more, then the next frequency. An alarm sensor stays silent until a door moves. |

- **Cannot tell:** Whose sensor or remote it is, and where it is. Many sensors use a protocol that the decoder does not know, and then stay unseen.
- **Tried with a radio:** no. Tested with recordings of real devices, so 24 and 24 dB of gain are only a starting point.
- **See also:** `catch-short-bursts`, `adjust-the-gain`
