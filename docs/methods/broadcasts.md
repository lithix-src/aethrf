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

- **Cannot tell:** Names and programs of stations. Only listening to one reads the text that it sends along, with hear-a-broadcast. Mark a name that you know as your own knowledge.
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
| The record of weather radio has alerts | Warnings or tests that were sent meanwhile. The kind test means that nothing is happening. An empty list only means that none was sent while the station listened. | Name the title, the areas and until. Say if confirmed is false, and point to weather.gov or local officials for what holds now. |
| station_heard is false | Probably only static. | Try the next channel, then a better place for the antenna. |
| The error is about the frequency | Only FM radio and NOAA weather radio can become sound, for everyone. | Do not try others. Say why. |

- **Cannot tell:** What was said or played, beyond what station_text and alerts say. You get no sound, so never describe it.
- **Tried with a radio:** partly. Listening from the page worked with a HackRF One on 2026-12-26. A recording that an agent requested is untried.
- **See also:** `list-fm-stations`, `check-reception`

## Receive a television channel for a person to watch

Someone wants to watch television, or to know which programs a channel has. ID: `watch-television`.

- **Needs:** A radio that receives a whole channel at once, which a HackRF does. A window that faces the transmitters.
- **Time:** A scan of a few seconds, and 10 seconds for each channel that you try.
- **Recipes:** `find-television-uhf`, `find-television-vhf`

1. Which channels arrive? Follow measure-wide-blocks, or scan the band here. The strongest blocks come first.<br>`aetherrf_submit_scan` with `{"profile_id":"find-television-uhf","start_within_seconds":300}`
2. Wait for it. Repeat while the state is queued, running or stopping. If it ends without observation_id, reason says why, and nothing was measured.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan
3. Read how many signals there are, and how far above the noise.<br>`aetherrf_read_observations`; `observation_id`: observation_id of the finished job
4. Find a recipe of the class broadcast_tv that is usable. Without one you cannot record. A person can press Watch on the page.<br>`aetherrf_list_profiles`
5. Record the channel. Any frequency of it is right.<br>`aetherrf_submit_scan` with `{"start_within_seconds":300}`; `profile_id`: The recipe of step 4; `tune`: A frequency inside of the block and the length, such as {"frequency_hz": 539000000, "seconds": 10}. program chooses one that an earlier record listed
6. Wait for it. Repeat while the state is queued, running or stopping. If it ends without observation_id, reason says why, and nothing was measured.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan
7. Read television in it. programs has what the channel carries, and shown says which one was recorded.<br>`aetherrf_read_observations`; `observation_id`: observation_id of the finished job
8. Show it to the person.<br>`aetherrf_show_visual` with `{"visual":"video"}`; `observation_id`: The same

**Complete when:** received is true for the channel and videos has one that is available, or each strong block was tried once.

| You see | It means | Then |
| --- | --- | --- |
| received is true, and videos has an entry | The channel was read, and the person can watch it. | Name the programs with the numbers that a television shows, and say that the names are the station's own claim. |
| no_picture is not_readable | A station is there, too weak or with too many echoes. | Ask for a better place for the antenna, then try the next strongest channel. |
| no_picture is no_station | Nothing arrives that can be read. It can still be ATSC 3.0. It does not mean that there is no television. | Try the next strongest channel, then a better place for the antenna. |
| A program has encrypted | It stays closed, for everyone. | Choose another program. Do not look for a way around it. |
| The error is adapter_unavailable | No radio of this station can do it, or the program for the picture is missing. | Say so. Nothing else that you can ask for helps. |

- **Cannot tell:** What was shown or said. You get no picture and no sound, so never describe them.
- **Tried with a radio:** no. Tested from the antenna's samples to the video with made-up channels only.
- **See also:** `measure-wide-blocks`, `adjust-the-gain`, `check-reception`

## Receive the pictures that the space station sends

Someone wants pictures from the International Space Station, or asks when and how they can be received. ID: `receive-space-pictures`.

- **Needs:** A HackRF, and an antenna outside or at a window with much sky. The space station sends only on a few announced days, and arrives only while it is above the horizon.
- **Time:** 10 minutes for each pass. There are some 4 to 6 passes a day, in two groups.
- **Recipes:** `find-pictures-437`, `find-pictures-145`

1. Ask the person two things that the station cannot know: whether pictures are announced for today, which www.ariss.org says, and when the space station passes their place, which www.heavens-above.com says. Without both a look is wasted.
2. See whether pictures came before, and whether this station can receive them now.<br>`aetherrf_find_signals` with `{"entry_id":"space-pictures-437"}`
3. Look for 10 minutes, from 1 or 2 minutes before the pass. Use 437.55 MHz unless the announcement names 145.8 MHz, which is find-pictures-145.<br>`aetherrf_submit_scan` with `{"profile_id":"find-pictures-437","start_within_seconds":60}`
4. Wait for it. It takes 10 minutes, so do something else and ask again then. If it ends without observation_id, reason says why.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan
5. Read pictures in it. An empty list means that it looked and none came.<br>`aetherrf_read_observations`; `observation_id`: observation_id of the finished job
6. Show them to the person.<br>`aetherrf_show_visual` with `{"visual":"pictures"}`; `observation_id`: The same

**Complete when:** A picture came and the person can see it, or one pass on an announced day was watched from beginning to end.

| You see | It means | Then |
| --- | --- | --- |
| pictures has entries | These came from the space station. | Show them. Say how many lines arrived if some are missing. The next picture begins up to 2 minutes after one ends. |
| Many lines are missing | The space station was low, or something hid it. | Try the highest pass of the day, with the antenna outside. |
| pictures is empty | Nothing readable arrived in these minutes. It does not mean that none was sent. | Check the day, the time of the pass and the frequency with the person, before another look. |
| The error is adapter_unavailable | No radio of this station can receive them. | Say so. Nothing else that you can ask for helps. |

- **Cannot tell:** What is in a picture, because you get only its size, unless the person tells you. Where the space station is. What is said on these frequencies, which stays closed for everyone.
- **Tried with a radio:** no. Tested from the antenna's samples to the picture with made-up signals only, also with the shift that its speed causes.
- **See also:** `check-reception`, `adjust-the-gain`, `look-at-a-frequency`
