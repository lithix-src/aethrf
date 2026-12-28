# Methods: answer questions, and work well

Back to [all methods](../METHODS.md) or the [README](../../README.md). This page is
written by `task docs:bands` from `internal/library/methods`, the same files that `GET /v1/library` and the
agents' tool `aetherrf_read_library` use. Do not edit it here.

## Find out why a signal became weaker

A signal dropped, jumps up and down, or is gone, and someone asks why. ID: `explain-a-drop`.

- **Needs:** Several scans before and after, made with the same settings.
- **Time:** Reading only. One more scan shows whether it lasts.

1. See when it happened, and by how much. jumps are steps of 10 dB or more that lasted. gaps are times when nobody could look.<br>`aetherrf_read_history`; `frequency_hz`: The signal that dropped
2. Did others drop at the same moment? This decides the most. Look at two or three other signals that are always on the air, such as FM stations, at the same time.<br>`aetherrf_read_history`; `frequency_hz`: Another strong station in the same band
3. Read the record of the drop. Its highlights count how many signals jumped together.<br>`aetherrf_read_observations`; `observation_id`: observation_id of the jump
4. See what the station can explain, such as other gains or another receiver.<br>`aetherrf_read_changes`; `observation_id`: The same record
5. See whether the station was off or without a receiver just before.<br>`aetherrf_read_coverage`; `from`: One hour before the drop; `to`: One hour after it

**Complete when:** You know the time, the size, how many others dropped with it, and whether settings or an outage explain it.

| You see | It means | Then |
| --- | --- | --- |
| Most signals of the band dropped together | This side is the first thing to doubt, such as antenna, cable, plug, or electronics nearby. | Ask what changed in the room at that time. Say that the cause is not recorded. |
| Only this one dropped | Either side is possible. The transmitter may have changed, or something stands in its way. | Watch it for a day before you say more. |
| A change with explained true | The two scans were measured differently, or that is normal in this band. | Give that reason, and stop. |
| It drops and returns at the same hours each day | A pattern, and still no cause. | Give the hours, and ask what runs at those times. |

- **Cannot tell:** The cause, unless the station recorded one. Never present a guess as the reason.
- **Tried with a radio:** partly. Real FM histories with drops of about 20 dB led to this method on 2026-12-27. Their cause has not been found.
- **See also:** `check-reception`, `find-what-changed`

## Find out what is new or missing

Someone asks whether anything is new, unusual or gone in a band. ID: `find-what-changed`.

- **Needs:** At least 12 earlier scans with the same recipe and settings.
- **Time:** Reading only, if a standing duty watches the band.

1. See which band is watched by a standing duty. Only there is it known what is usual.<br>`aetherrf_list_profiles`
2. Take the newest scan of that recipe.<br>`aetherrf_read_observations` with `{"limit":1}`; `profile_id`: A profile_id with duties
3. Ask for the changes. Do not compare numbers yourself.<br>`aetherrf_read_changes`; `observation_id`: observation_id of step 2
4. For each change without an explanation, see since when.<br>`aetherrf_read_history`; `frequency_hz`: frequency_hz of the change

**Complete when:** Every change is named as explained or unexplained, with since. Repeat for each watched band that the question covers.

| You see | It means | Then |
| --- | --- | --- |
| state is compared and changes is empty | Nothing stands out from what is usual. | Say so, with the time of the scan. |
| A change with explained false | It is unusual, and nobody knows why. | Pass it on like that. If it matters, scan again to see whether it lasts. |
| state is too_few_scans | Nothing can be called unusual yet. | Use learn-what-is-usual, or name a record to compare with in baseline_id. |
| unwatched on a change | The station was blind just before, so it may have begun earlier. | Say “since … or earlier”. |

- **Cannot tell:** Causes, and who transmits.
- **Tried with a radio:** no. The limits of 6 and 8 dB were chosen with made-up signals.
- **See also:** `learn-what-is-usual`, `explain-a-drop`, `name-a-signal`

## Watch a band until it is known what is usual

Someone wants to be able to notice changes in a band later, or a question needs days of data. ID: `learn-what-is-usual`.

- **Needs:** The receiver now and then. Each scan delays other work by its length.
- **Time:** 12 scans, so 3 hours at one every 15 minutes. A day shows what the hours do.
- **Recipes:** `find-fm-radio`

1. See what is watched already, and how often.<br>`aetherrf_list_profiles`
2. See what one scan costs, and whom it would delay.<br>`aetherrf_estimate_scan` with `{"profile_id":"find-fm-radio"}`
3. Add a standing duty. Take the recipe of the band that you want in place of this example. It needs the right to manage, so without that propose it to the owner.<br>`aetherrf_set_duty` with `{"cadence_seconds":900,"duty_id":"watch-fm","profile_id":"find-fm-radio"}`
4. After 12 scans use find-what-changed. After a day look at its history.

**Complete when:** aetherrf_read_changes answers compared, and not too_few_scans.

| You see | It means | Then |
| --- | --- | --- |
| The band is watched already | The data is there. | Do not add a second duty. Read its records. |
| The estimate names a duty that would start late | The schedule is full at that moment. | Choose a longer cadence. |
| The step is not usable | You may not change the schedule. | Propose recipe, cadence and reason to a person. |

- **Cannot tell:** What happened before the watching began, and between two scans.
- **Tried with a radio:** partly. Standing duties on the FM band ran for days with a HackRF One. What they make of real changes has not been judged.
- **See also:** `find-what-changed`

## Say what happened at an earlier time

Someone asks what was there last night, on Monday, or during a certain hour. ID: `answer-about-the-past`.

- **Needs:** That the station was running then.
- **Time:** Reading only. No scan can look back.

1. Was anyone looking? Ask this first, with the exact time. People mean their own time zone, and the station uses UTC.<br>`aetherrf_read_coverage`; `from`: Start of the time in UTC; `to`: End of the time in UTC
2. Read the records of that time. If there are many, narrow them with signal_from_hz and signal_to_hz, or follow next_page_token.<br>`aetherrf_read_observations` with `{"limit":20}`; `from`: The same start; `to`: The same end
3. Open the ones that matter, and begin with their highlights.<br>`aetherrf_read_observations`; `observation_id`: One of these records
4. For one frequency, the levels over that time say more than single records.<br>`aetherrf_read_history`; `frequency_hz`: The frequency in question; `from`: The same start; `to`: The same end

**Complete when:** Every part of the time is accounted for, as observed, idle or a gap, and no next_page_token is left unread.

| You see | It means | Then |
| --- | --- | --- |
| Records, and what was asked about is in them | It was there at these moments. | Give times in the person's time zone. |
| Records without it | Nothing stood out while the station looked. | Say which moments those were. Between scans nobody looked. |
| idle, or a gap | Nobody was looking. | Say that it is not known. Never say that nothing was there. |
| A record without a spectrum | Retention removed it. Signals that were found before remain. | Use what is left, and say what is missing. |

- **Cannot tell:** What happened between two scans, or while the station was off.
- **Tried with a radio:** no. Tested with made-up records.
- **See also:** `find-what-changed`, `explain-a-drop`

## Find out whether the gain is too high or too low

A reading is poorer than expected although reception works, or strong signals show up where they should not be. ID: `adjust-the-gain`.

- **Needs:** The right to change gains for a scan, and that the owner allows it. Otherwise propose the values.
- **Time:** Two or three short scans. Change one thing at a time.

1. Read the settings of the poor record in applied_gains.<br>`aetherrf_read_observations`; `observation_id`: The poor record
2. Read its background. middle_db is close to the noise if most of the range is empty.<br>`aetherrf_read_spectrum` with `{"points":20}`; `observation_id`: The same record
3. Scan with other gains. Above -60 dB, take 10 to 20 dB off the VGA gain. Below -80 dB, add 8 dB to the LNA gain. LNA goes in steps of 8 up to 40, and VGA in steps of 2 up to 62. Amplifier and antenna power stay off.<br>`aetherrf_submit_scan` with `{"start_within_seconds":300}`; `gain_overrides`: All four values, such as {"lna_gain_db": 32, "vga_gain_db": 20, "amp_enabled": false, "bias_tee_enabled": false}; `profile_id`: The recipe of the poor record
4. Wait for it, then compare what counts, which is above_noise_db of the same signal, or the number of messages. The level alone says nothing, because gain lifts the noise too.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan

**Complete when:** Two settings were compared on the same signal within a few minutes, and one was better.

| You see | It means | Then |
| --- | --- | --- |
| More gain, and signals stand out more | The gain was too low. | Propose a recipe with the better values to the owner. |
| More gain, and signals stand out as before | The noise comes from outside. More gain does not help. | Use the lower gain, and advise a better place for the antenna. |
| Less gain, and odd signals disappear | They were made in the receiver by strong transmitters nearby. | Keep the lower gain. |

- **Cannot tell:** Strength in absolute terms. Levels are relative, and records with other gains cannot be compared with older ones.
- **Tried with a radio:** partly. For aircraft, -48 dB of background was too high with a HackRF One, and about -65 to -75 dB is the target. The other limits are a judgement.
- **See also:** `check-reception`

## Work with few scans and little waiting

You have a budget of scans, the receiver is busy, or a task needs several looks. ID: `spend-few-scans`.

- **Needs:** Nothing.
- **Time:** One receiver serves everyone, and one scan runs at a time.

1. See who has the receiver, how many scans you have left, and when your access ends.<br>`aetherrf_get_status`
2. Read what is there. Standing duties scan by themselves, so the answer often exists.<br>`aetherrf_read_observations` with `{"limit":5}`
3. Write down what you still need to know. Choose one recipe that covers most of it. A band scan answers for all frequencies in it at once.
4. See what it costs, and whom it delays.<br>`aetherrf_estimate_scan`; `profile_id`: The recipe that you chose
5. Request it with one key for this intention. No reply? Repeat the call with the same key.<br>`aetherrf_submit_scan` with `{"start_within_seconds":600}`; `profile_id`: The same recipe
6. Wait in one call, and not in many short ones.<br>`aetherrf_read_jobs` with `{"wait_seconds":20}`; `job_id`: job.job_id of the scan

**Complete when:** The question is answered, or you know which scan would answer it.

| You see | It means | Then |
| --- | --- | --- |
| held_by is owner_stop | The owner stopped all scans. | Request none. Answer from records. |
| The job is expired | The receiver was busy for too long, and nothing was scanned. | Ask again with a longer start_within_seconds and a new key. |
| scans_left is 0 | Your budget is used. Reading still works. | Answer with what you have, and say what is missing. |

- **Cannot tell:** How long others will keep the receiver.
- **Tried with a radio:** no. Tested with simulated and scripted receivers.
- **See also:** `answer-about-the-past`

## Find out why something failed

A scan failed, records are missing, an agent cannot connect, the model gives no answer, or someone asks what went wrong. ID: `why-something-failed`.

- **Needs:** Nothing. It works without a radio.
- **Time:** Two or three calls. The log goes back days to weeks.

1. See how the station is now. A problem in the log may be long over.<br>`aetherrf_get_status`
2. Read each problem of the last day once, with what it means and what to do.<br>`aetherrf_read_logs`
3. If the question is about one scan, call the same tool with its job_id. For the network, the journal or the model, call it with part.
4. If time is missing in the records, see when the station was not watching.<br>`aetherrf_read_coverage`; `from`: Start of the time in question, such as 2026-12-28T00:00:00Z; `to`: Its end

**Complete when:** You can name the entry that fits the time and the thing that failed, or say that the log has none.

| You see | It means | Then |
| --- | --- | --- |
| An entry with the same time and job or part | That is what the station noticed. The first entry of a series is mostly the cause, and later ones follow from it. | Tell what it means and its advice. If you may not do it, name who can. |
| over_at in a problem | It was over at that time. | Say so, and do not ask anyone to repair it. |
| No entry that fits | The station noticed nothing, or limited is true and you may not see it, or it was before kept_since. | Say which of the three it is. Do not guess a cause. |

- **Cannot tell:** What went wrong outside of the station, such as in Docker, on the computer, or in the program that called it.
- **Tried with a radio:** no. Tested with scripted faults.
- **See also:** `check-reception`, `explain-a-drop`
