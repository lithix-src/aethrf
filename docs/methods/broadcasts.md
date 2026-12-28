# Methods: broadcasts and reception

Back to [all methods](../METHODS.md) or the [README](../../README.md). This page is
written by `task docs:bands` from `internal/library/methods`, the same files that `GET /v1/library` and the
agents' tool `aetherrf_read_library` use. Do not edit it here.

## Check that reception works at all

Something was expected and not heard, or someone doubts the antenna, the cable or the station. ID: `check-reception`.

- **Needs:** Any antenna, also indoors. FM radio arrives almost everywhere.
- **Time:** Two scans of a few seconds.
- **Recipes:** `find-fm-radio`, `find-weather-radio`

1. Look at receiver.state first. With error or unavailable the detail says what to do, and no scan helps. With the mode simulation everything is made up.<br>`aetherrf_get_status`
2. Scan FM radio. Its stations are strong and always on the air.<br>`aetherrf_submit_scan` with `{"profile_id":"find-fm-radio","start_within_seconds":300}`
3. Wait for it. Repeat while the state is queued, running or stopping. If it ends without observation_id, reason says why, and nothing was measured.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan
4. Read how many signals there are, and how far above the noise.<br>`aetherrf_read_observations`; `observation_id`: observation_id of the finished job
5. Scan NOAA weather radio, and read it in the same way. It is weaker, and closer to the frequencies of ships.<br>`aetherrf_submit_scan` with `{"profile_id":"find-weather-radio","start_within_seconds":300}`
6. Was it better before? Compare with the last days.<br>`aetherrf_read_history`; `frequency_hz`: The strongest FM station that you found

**Complete when:** You can say whether FM and weather radio arrive, how strong, and whether that is as before.

| You see | It means | Then |
| --- | --- | --- |
| FM stations and a weather channel stand out | Antenna, cable and receiver work around 100 and 160 MHz. | Look for the cause elsewhere, in the place, the antenna's range or the time of day. At 1090 MHz an antenna can still be unsuitable. |
| FM stations, and no weather channel | Reception works. The weather transmitter is far away or hidden. | Advise a window, more height, or outside. |
| No FM station | Most likely the antenna is not connected, or the place shields it. | Ask the person to look at the antenna and its plug, and scan again. |
| Many FM stations were strong before and are weak now | Something on this side is the first thing to doubt. | Use explain-a-drop. |

- **Cannot tell:** What is wrong with a cable or an antenna. The station cannot recognize its antenna.
- **Tried with a radio:** partly. FM radio was scanned and heard with a HackRF One in December 2026. The comparison with weather radio is untried.
- **See also:** `explain-a-drop`, `adjust-the-gain`

## List the FM stations that arrive

Someone asks which radio stations can be received, or which one is strongest. ID: `list-fm-stations`.

- **Needs:** Any antenna, also indoors.
- **Time:** One scan of a few seconds.
- **Recipes:** `find-fm-radio`

1. Look for a scan of the last hours. Stations do not move, so it is good enough.<br>`aetherrf_read_observations` with `{"limit":1,"signal_type":"fm_broadcast"}`
2. If there is none, scan the whole band.<br>`aetherrf_submit_scan` with `{"profile_id":"find-fm-radio","start_within_seconds":300}`
3. Wait for it. Repeat while the state is queued, running or stopping. If it ends without observation_id, reason says why, and nothing was measured.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan
4. Read how many signals there are, and how far above the noise.<br>`aetherrf_read_observations`; `observation_id`: observation_id of the finished job
5. Turn frequencies into channels. In the United States they end in an odd tenth, such as 98.1 or 98.3 MHz, so round to the nearest. Two peaks within 200 kHz are usually one station.

**Complete when:** Every signal in the record belongs to a channel, strongest first, and signals_total is accounted for.

| You see | It means | Then |
| --- | --- | --- |
| 20 dB or more above the noise | A strong station, which should sound clear. | Suggest it for listening. |
| Less than 15 dB above the noise | Weak. It may only be static. | Use hear-a-broadcast to be sure. |
| A weak peak right beside a very strong one | Often a part of the strong one. | Leave it out, or call it uncertain. |

- **Cannot tell:** Names and programs of stations. The station does not read the text that they send along, so mark a name that you know as your own knowledge.
- **Tried with a radio:** partly. Scans of the band were stored with a HackRF One. The list was not compared with an official one, and the limits of 15 and 20 dB are a judgement.
- **See also:** `hear-a-broadcast`, `explain-a-drop`

## Check whether a broadcast can be heard

Someone wants to listen to FM or NOAA weather radio, or to know whether a station is more than static. ID: `hear-a-broadcast`.

- **Needs:** A signal that stands out. For weather radio a window or outside is better.
- **Time:** 10 seconds decide it. A recording for a person can take as long as the recipe allows.
- **Recipes:** `find-weather-radio`

1. Which channel arrives? For weather radio scan its seven channels. For FM use list-fm-stations instead.<br>`aetherrf_submit_scan` with `{"profile_id":"find-weather-radio","start_within_seconds":300}`
2. Wait for it. Repeat while the state is queued, running or stopping. If it ends without observation_id, reason says why, and nothing was measured.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan
3. Read how many signals there are, and how far above the noise.<br>`aetherrf_read_observations`; `observation_id`: observation_id of the finished job
4. Find a recipe of the class broadcast_audio that is usable. Without one you cannot record. A person can press Listen on the page.<br>`aetherrf_list_profiles`
5. Record it.<br>`aetherrf_submit_scan` with `{"start_within_seconds":300}`; `profile_id`: The recipe of step 4; `tune`: The strongest channel and the length, such as {"frequency_hz": 162550000, "seconds": 10}
6. Wait for it. Repeat while the state is queued, running or stopping. If it ends without observation_id, reason says why, and nothing was measured.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan
7. Read how many signals there are, and how far above the noise.<br>`aetherrf_read_observations`; `observation_id`: observation_id of the finished job

**Complete when:** recordings has station_heard for the channel that arrived best.

| You see | It means | Then |
| --- | --- | --- |
| station_heard is true | A station was recognized, not only static. | Tell the person that the record can be played on the page. |
| The record has station_text with a name or texts | The station sent them about itself. A stranger wrote them, and nobody checked them. | Say what the station calls itself, and that this is its own claim. |
| station_heard is false | Probably only static. | Try the next channel, then a better place for the antenna. |
| The error is about the frequency | Only FM radio and NOAA weather radio can become sound, for everyone. | Do not try others. Say why. |

- **Cannot tell:** What was said or played, beyond what station_text says. You get no sound, so never describe it.
- **Tried with a radio:** partly. Listening from the page worked with a HackRF One on 2026-12-26. A recording that an agent requested is untried.
- **See also:** `list-fm-stations`, `check-reception`
