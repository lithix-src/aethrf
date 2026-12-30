# Plan: one refresh for everything that arrives here

Back to the [README](../../README.md). It continues [the short list of channels](CHANNELS.md) and the [finder](WP7.md), and is proven by
[scenario BS](../specs/SCENARIOS_REFRESH.md#bs-one-refresh-for-everything). How to use it: [Refresh](../REFRESH.md).

The owner on 2026-12-30: “it should be easy, and backend consistently done, but still easily doable manual by the user to instantly do so in
refreshing available signals from their current location and making those available across the spectrum of signal type (i.e. user can see more
tv channels from this area, or radio stations that were quite suddenly have a lot of traffic that makes sense to pay attention to)”.

## What was there, and what becomes of it

| Before | Now |
| --- | --- |
| A button **Look now** in each list of channels, one in the finder, one for the reception check | One button, **Refresh**, for all of it |
| **Look every 30 minutes** set up up to five schedules, and only for channels | The station keeps itself current. An owner or `manage` chooses how often, or turns it off |
| Nothing said that something was new or busier than usual. Changes had to be opened scan by scan | `news` in `GET /v1/refresh`, at most 5, in front on the first page |
| After a move, old channels stayed until three looks missed them | Naming another antenna, or a move, starts everything afresh |

## A round

A refresh is a round of short steps, always in this order, with recipes that exist:

| Kind | Recipes | About |
| --- | --- | --- |
| `television` | `find-television-uhf`, `-vhf`, `-low` | 10 s |
| `fm_radio` | `find-fm-radio` | 5 s |
| `weather_radio` | `find-weather-radio` | 5 s |
| `aircraft` | `find-aircraft-short` | 20 s |
| `ships` | `find-ship-short` | 60 s |
| `sensors` | `find-devices-433-short` | 45 s |
| `everything` | `reception-check` | 25 s |

Pictures of the space station are left out: there is something to receive only for some minutes of some days.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| Who does the steps? | The station, one at a time, as ordinary jobs. Each needs the usual checks | Everything about jobs, records and events stays true |
| In whose name? | Whoever asked, with their recipes and the scans of their grant. A round of the station's own has no name | Nobody gets around a limit with it |
| What if someone wants the radio? | A step **gives way**: it ends as `cancelled` with `made_way`, keeps nothing, and is taken again when the radio is free | Watching must start at once, and a refresh can wait. It is the only job that does, and it says so |
| And a schedule? | It takes its turn between two steps, at most a minute late | A schedule is a promise, and a minute rarely matters |
| Two requests at once? | The second joins the round that runs. One of the station's own becomes theirs, with the kinds that they want | A repeated request costs nothing, so no key is needed |
| By itself: when? | Each kind whose newest look is older than 30 minutes, as soon as a radio is free and nobody waits | It follows from the records, so a restart or a scan of someone else needs no special case |
| And on failure? | The round ends, and the next one comes after the usual time | A radio that is gone must not fail eight times |
| What does it cost? | About 3 minutes of radio in every 30, and about 5 MB a day | Told in the document. `every: 0s` turns it off |
| After an update? | It is on | The owner asked for it to be consistent |

## What is news

Only what the records prove, each with the two numbers behind it. Never who, and never why.

| `state` | Rule |
| --- | --- |
| `new` | A television channel, FM station or weather channel stands out in the newest look, and in neither of the two looks before |
| `busier` | Aircraft, ships or sensors, or signals of one kind in the look at everything: at least twice the usual number, at least 3 more, and more than in 9 of 10 looks before. Needs 5 looks before |
| `changed` | The look at everything has a signal that [cannot be explained](../HIGHLIGHTS.md) |

- After a first look nothing is news, because nothing is known to compare with. It says so.
- It is gone when its look is older than two hours.
- A kind that is busier is shown as a number. It gives no sound and no content that was not allowed before.

## A move

A station can be carried around. Everything “here” then counts only from the arrival on: channels, the finder, the usual level, news.
`POST /v1/refresh` with `moved: true` says so by hand, for owners and `manage`, like naming an antenna. The coming part about the place of
the station calls the same thing when it notices. No place is passed on, only the time. Radios on other computers did not move.

## Not in this part

- Traffic of a kind while nobody looks. Between two looks nothing is known, and the page says when the last one was.
- A list for each place where the station has been.
