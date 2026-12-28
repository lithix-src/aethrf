# Methods: look for signals

Back to [all methods](../METHODS.md) or the [README](../../README.md). This page is
written by `task docs:bands` from `internal/library/methods`, the same files that `GET /v1/library` and the
agents' tool `aetherrf_read_library` use. Do not edit it here.

## Survey everything that is on the air, and look closer where it is interesting

Someone asks what can be received here, wants a general scan, or wants you to explore and decide yourself where to look. ID: `survey-the-air`.

- **Needs:** Any antenna. What it finds depends on it.
- **Time:** One look at everything takes under a minute. The closer looks take most of the time.
- **Recipes:** `reception-check`, `look-closer`

1. See what was received in the last hour. check.looked_at says when somebody last looked at everything.<br>`aetherrf_find_signals` with `{"limit":20,"rank":"active_now"}`
2. If that is older than an hour, look at everything from 1 MHz to 6 GHz once.<br>`aetherrf_submit_scan` with `{"profile_id":"reception-check","start_within_seconds":300}`
3. Wait for it. Repeat while the state is queued, running or stopping. If it ends without observation_id, reason says why, and nothing was measured.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan
4. Read what the station made of the check. kinds counts everything that was found, signals has the strongest, and look_closer names at most 5 places, unnamed signals first.<br>`aetherrf_read_snapshot`; `observation_id`: observation_id of the finished job
5. Take the places of look_closer one after the other. read_messages means its profile_id without a range. Add a place of your own if something else is unusual here. A place needs no name to be worth it.<br>`aetherrf_submit_scan` with `{"profile_id":"look-closer","start_within_seconds":300}`; `range`: The range of the place
6. Wait for it. Repeat while the state is queued, running or stopping. If it ends without observation_id, reason says why, and nothing was measured.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan
7. Read it. It shows width and shape much better than the check. For one that stays unknown, use name-a-signal.<br>`aetherrf_read_snapshot`; `observation_id`: observation_id of the closer look
8. Follow the method for kinds that carry messages. read-aircraft, read-ships and read-sensors are worth a try even if the check showed nothing there, because it misses short bursts.

**Complete when:** Each group of signals is named or called unknown, and each place that you chose had its closer look. Stop then. Say what you chose and why, and which ranges you did not look at closely.

| You see | It means | Then |
| --- | --- | --- |
| Many signals in FM radio, television and phone bands | Reception works, and these are always on the air. | Mention them in one line, and spend your scans on the rest. |
| A signal of the type unknown | The band table has no entry. Nobody knows yet what it is. | Use name-a-signal. Report it as unidentified, with frequency, width and strength. |
| reading: doubtful | Something speaks against it being a true signal of its kind. because says what. | Leave it out, or say so with the reason. |
| Hardly anything, not even FM radio | The antenna or its connection is the first thing to doubt. | Use check-reception. |

- **Cannot tell:** What was silent at that moment. Each frequency is looked at for only a tiny part of the time.
- **Tried with a radio:** no. The check was tested with the real programs and a stand-in for the radio, where it took about 10 seconds.
- **See also:** `name-a-signal`, `look-for-a-kind`, `check-reception`

## Look for one kind of signal

Someone names a kind of signal, such as weather balloons or two-way radio, that no other method is made for. ID: `look-for-a-kind`.

- **Needs:** The finder's needs and antenna_advice say it for each kind.
- **Time:** One scan of a few seconds for what is always on the air. For what comes and goes, use catch-short-bursts.

1. Find its entry. The query takes words or a frequency.<br>`aetherrf_find_signals`; `query`: One or two words for the kind
2. Read the entry in full. look says how it appears, when at what times, and output what you can get.<br>`aetherrf_find_signals`; `entry_id`: entry_id of the best match
3. Does reception show a recent look? Then read that record. Otherwise scan once, with decoder_profile_id if there is one, and profile_id if not.<br>`aetherrf_submit_scan` with `{"start_within_seconds":300}`; `profile_id`: decoder_profile_id or profile_id of the entry
4. Wait for it. Repeat while the state is queued, running or stopping. If it ends without observation_id, reason says why, and nothing was measured.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan
5. Read what the station made of it. check says what matters in this kind, and fits and because compare each signal with it.<br>`aetherrf_read_snapshot`; `observation_id`: observation_id of the finished job

**Complete when:** You compared what was measured with how the kind should look, and with when it is on the air.

| You see | It means | Then |
| --- | --- | --- |
| A signal in the range that looks as described | Probably this kind. The type comes from the frequency alone. | Say “probably”, with frequency and strength. |
| A signal in the range that looks different | It may be something else, or a strong transmitter that shows up where it is not. | Use name-a-signal. |
| No signal, and the kind comes in bursts or passes | One scan proves nothing. | Use catch-short-bursts, at a time that when names. |
| No signal, and ease is hard or the antenna does not fit | That was to be expected with this setup. | Say what it would take, from needs. |

- **Cannot tell:** Who transmits. What is said in phones, pagers and two-way radio is never played or read.
- **Tried with a radio:** partly. FM radio and aircraft were found this way with a HackRF One. The other kinds are untried.
- **See also:** `catch-short-bursts`, `name-a-signal`

## Catch something that comes and goes

A signal is on the air only now and then, such as two-way radio, gadgets or small aircraft on 978 MHz, and one scan missed it. ID: `catch-short-bursts`.

- **Needs:** What the finder says for the kind.
- **Time:** Five scans, spread over at least half an hour. More looks find more than longer ones.

1. See what is known. pattern is bursts or passes for such signals, and records may already show it.<br>`aetherrf_explain_frequency`; `frequency_hz`: The middle of the range
2. Can messages be read there? Then stop here, and use the method for them. It listens all the time and finds far more than scans do.
3. Scan the range with the recipe of its finder entry.<br>`aetherrf_submit_scan` with `{"start_within_seconds":600}`; `profile_id`: profile_id of the narrowest entry that covers it
4. Wait for it. Repeat while the state is queued, running or stopping. If it ends without observation_id, reason says why, and nothing was measured.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan
5. Repeat steps 3 and 4 until there are five scans. Then see all of them together.<br>`aetherrf_read_history`; `frequency_hz`: Where a signal showed up, or the usual channel

**Complete when:** Five scans over half an hour are done. Report in how many of them something was there, and at which frequencies.

| You see | It means | Then |
| --- | --- | --- |
| Signals in some of the scans, on changing frequencies | Several channels are in use. That is typical for two-way radio. | List the channels, and how often each one was busy. |
| A signal in every scan at the same strength | It does not come and go. | Use name-a-signal. |
| Nothing in five scans | It was silent each time, or too weak for this antenna. | Propose a standing duty, as in learn-what-is-usual, so that the station keeps looking by itself. |

- **Cannot tell:** How long a burst lasted, and how many were missed. A scan with many sweeps stores their mean, so a short burst looks weaker than it was.
- **Tried with a radio:** no. Tested with made-up signals.
- **See also:** `learn-what-is-usual`, `name-a-signal`

## Work out what a signal probably is

A signal stands out and nobody knows what it is, or the name that it got looks doubtful. ID: `name-a-signal`.

- **Needs:** Nothing more than what recorded it.
- **Time:** Reading is enough at first. One narrow scan shows its width.
- **Recipes:** `look-closer`

1. Read what the station made of the record. Note its width_hz, shape, fits, reading and because.<br>`aetherrf_read_snapshot`; `observation_id`: The record that shows it
2. See what is normally there, and what it looks like.<br>`aetherrf_explain_frequency`; `frequency_hz`: frequency_hz of the signal
3. Not in it, or not clear? See the shape itself. Take 5 MHz on either side first, and then a range about three times as wide as the signal.<br>`aetherrf_read_spectrum` with `{"points":60}`; `from_hz`: Below the signal; `observation_id`: The same record; `to_hz`: Above the signal
4. See whether it is always there. It takes several scans with the same settings.<br>`aetherrf_read_history`; `frequency_hz`: frequency_hz of the signal
5. Are the bins too wide to see the width? Then look closer once, and repeat step 1 with the new record.<br>`aetherrf_submit_scan` with `{"profile_id":"look-closer","start_within_seconds":300}`; `range`: An object with from_hz and to_hz, in whole MHz: from 5 MHz below the signal to 5 MHz above it
6. Compare width, shape and pattern with guide.look.

**Complete when:** You have four facts, which are frequency, width, shape and whether it stays. Then say what fits, and what does not.

| You see | It means | Then |
| --- | --- | --- |
| A rounded hill about 200 kHz wide at 88 to 108 MHz | An FM radio station. | Use list-fm-stations. |
| A flat block about 6 MHz wide, in a television band | A digital television channel. | Use measure-wide-blocks. |
| A flat block 5 to 100 MHz wide, in a phone band | A cell tower. | Name the band. Its content is encrypted and never read. |
| One bin wide, always there, and at a round frequency such as a multiple of 10 MHz | Often a line from electronics nearby or from the receiver, and no transmitter. | Call it a possible false signal. |
| Nothing fits | It stays unidentified. | Report the four facts without a name. That is a good answer. |

- **Cannot tell:** Who transmits, and what it carries. The station knows the type from the frequency, unless basis is received or decoded.
- **Tried with a radio:** no. The shapes are those of the band table. They were compared with made-up signals only.
- **See also:** `measure-wide-blocks`, `catch-short-bursts`, `look-at-a-frequency`

## Find out what is on a frequency

Someone gives a frequency and asks what it is, or whether something is there. ID: `look-at-a-frequency`.

- **Needs:** Whatever the guide for that frequency says.
- **Time:** Usually no scan at all. One takes a few seconds.

1. Start here. case says how much is known, abilities what can be done there, and records who looked last.<br>`aetherrf_explain_frequency`; `frequency_hz`: The frequency in Hz, so 98.5 MHz is 98500000
2. See how strong it was in the last 24 hours.<br>`aetherrf_read_history`; `frequency_hz`: The same frequency
3. Too old, or nobody looked? Scan with a recipe that step 1 names. The one to read messages is best where there is one.<br>`aetherrf_submit_scan` with `{"start_within_seconds":300}`; `profile_id`: profile_id of the ability read_messages, or else of measure. If measure has a range, add it as range
4. Wait for it. Repeat while the state is queued, running or stopping. If it ends without observation_id, reason says why, and nothing was measured.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan
5. Read the new record.<br>`aetherrf_read_observations`; `observation_id`: observation_id of the finished job

**Complete when:** You can say what is normally there, whether something was there now, and since when.

| You see | It means | Then |
| --- | --- | --- |
| case: unknown | The band table has no entry. The station can only measure how strong it is. | Say that. Mark what you know yourself as your own knowledge. |
| signal_here is true, or a peak at the frequency | Something was on the air there. | Compare it with guide.look, or use name-a-signal. |
| No signal in a new scan | Nothing stood out then. | If pattern is bursts or passes, use catch-short-bursts before you say more. |
| case: out_of_range | The receiver works from 1 MHz to 6 GHz. | Say so, and stop. |

- **Cannot tell:** Who transmits there.
- **Tried with a radio:** partly. Histories of FM frequencies were read from real scans on 2026-12-27.
- **See also:** `name-a-signal`, `catch-short-bursts`

## Tell television channels and phone towers apart

Someone asks which television channels arrive, or a spectrum shows wide, flat blocks. ID: `measure-wide-blocks`.

- **Needs:** Any antenna for phones. For television, a window that faces the transmitters.
- **Time:** One scan for each band. They are on the air all day.
- **Recipes:** `find-television-uhf`, `find-television-vhf`, `find-phones-600`

1. Scan the band. This is television from channel 14 to 36. find-television-vhf has 7 to 13, and find-phones-600 the first phone band.<br>`aetherrf_submit_scan` with `{"profile_id":"find-television-uhf","start_within_seconds":300}`
2. Wait for it. Repeat while the state is queued, running or stopping. If it ends without observation_id, reason says why, and nothing was measured.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan
3. Do not count signals. A block can be listed as several, or as none if blocks fill most of the range. Read the shape instead. With 23 points each one is a channel in this range.<br>`aetherrf_read_spectrum` with `{"from_hz":470000000,"points":23,"to_hz":608000000}`; `observation_id`: observation_id of the finished job
4. A point whose low_db, middle_db and high_db are all well above the quietest points is a full channel. For 470 MHz and up, the channel is 14 + (from_hz - 470000000) / 6000000. For 174 to 216 MHz it is 7 + (from_hz - 174000000) / 6000000.

**Complete when:** Each 6 MHz channel of the range is called busy, empty or unclear.

| You see | It means | Then |
| --- | --- | --- |
| Lowest, middle and highest level are high together | A block fills the channel. | Give the channel that is transmitted. What a television shows can be another number. |
| Only high_db is high | Something narrow, and no television channel. | Use name-a-signal. |
| All points are about equally high | The gain may be too high, or the band is full. | Compare with a band that is known to be empty, or use adjust-the-gain. |

- **Cannot tell:** Which station or company it is, and how good a picture would be. Phone content is encrypted and never read.
- **Tried with a radio:** no. Tested with made-up signals.
- **See also:** `name-a-signal`, `watch-television`, `adjust-the-gain`
