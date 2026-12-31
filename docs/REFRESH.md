# See what arrives here, and what is new

One button looks again at everything that the station can receive where it is: television, FM, weather radio, aircraft, ships, sensors, and
the rest from 1 MHz to 6 GHz. The station also does it by itself. What is new or much busier than usual comes first, with the reason.
Built, and tested with made-up signals but **not yet with a radio**. Back to the [README](../README.md).

## On the page

The block **Here now** is at the top of **Station** and of **Live**.

| You see | It means |
| --- | --- |
| TV 3, FM 14, Aircraft 5 | How many the newest look found. A click leads to them |
| A dimmed one with a dash | Nobody has looked at all of it here in the last 7 days, or no radio of the station can |
| “Looked 4 min ago, looks by itself every 30 min” | How old the oldest of these looks is |
| **New** | A channel or station in the newest look, and in neither of the two before |
| **Busier** | At least twice as many as usual, at least 3 more, and more than in 9 of 10 looks before |
| **Changed** | A signal that [the records do not explain](HIGHLIGHTS.md) |

- **Refresh** does nine short looks, about 3 minutes in all. New channels show up as they are found. **Stop looking** ends it, and what was found stays.
- **It never stands in the way.** Press **Watch** in the middle of it and the channel starts. The refresh waits, and goes on when the radio is free.
  Only your schedules take turns with it.
- The two most important news are in sight, and **more** opens the rest, so that the panels below stay in reach.
- **Watch**, **Listen**, **Show the map** and **Look closer** beside the news do what they say. Sound and pictures exist only for public
  broadcasts, as everywhere. For the rest you see how much is on the air, and not what it is about.
- **Each kind, and how often** has the age of each look, and how often the station looks by itself: never, or every 15 minutes to 3 hours.

News are gone after two hours. The first looks at a place bring none, because there is nothing to compare with yet.

### If the station moves

Open **Each kind, and how often** and press **We are somewhere else now**. The lists start empty and fill up with what arrives at the new place.
Records stay. Without it, a channel of the last place goes after three looks. The map [asks by itself](PLACE.md#did-the-station-come-along) if you share where you are and it is far away. Radios on [another computer](RECEIVERS.md#on-another-computer) keep theirs.

## What it costs

With 30 minutes, the radio works about 3 minutes in every 30, only while nobody wants it, and stores about 5 MB a day, which
[retention](CONFIGURATION.md#retention) removes. `refresh.every: 0s` in the [settings file](CONFIGURATION.md#refresh) turns it off. **Refresh** still works then.

By itself it looks only at the kinds that are due. A scan or a schedule that covers one counts as a look. If the radio fails, it tries again after the usual time.

## What it cannot tell

- What happened between two looks. An aircraft that passed meanwhile is in none.
- Who is sending, or why there is more of it.
- That a band with 5 or more signals usually is twice as busy: the look at everything counts at most 8 in each band.
- That nothing is there. An empty list says only that nothing was heard, in 20 seconds for aircraft and in 60 for ships.

## Over the API

`GET /v1/refresh` needs `observe`, never uses the receiver, and says all of the above:

<!-- sample, prints "television" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
curl -s -H "$AUTH" "$AETHERRF/v1/refresh" |
  jq '{summary, looked_at, every_seconds, next_at, news_summary, news: [.news[] | {state, title, why, actions}], kinds: [.kinds[] | {kind, summary, looked_at}]}'
```

| Field | Use |
| --- | --- |
| `news[]` | At most 5, the most important first. Show `title` and `why`. `actions` says what fits, and `frequency_hz` or `from_hz` and `to_hz` where |
| `kinds[]` | How many there are `now`, how many are `usual`, when somebody looked, and whether a radio `can` |
| `round` | The refresh that runs, or the last one. `running`, `waiting` for a free radio, `done` or `ended` with a `reason` |

`POST /v1/refresh` starts one. It needs `submit`, and `finder` among the recipes of the login, or the single recipes. It answers `202` at once:

<!-- sample, prints "fm_radio" -->
```sh
curl -s -X POST -H "$AUTH" -H "Content-Type: application/json" $AETHERRF/v1/refresh -d '{"kinds":["fm_radio"]}' | jq .round.state
until curl -s -H "$AUTH" $AETHERRF/v1/refresh | jq -e '.round.state | . == "done" or . == "ended"' > /dev/null; do sleep 1; done
curl -s -H "$AUTH" $AETHERRF/v1/refresh | jq '.round | {state, reason, steps: [.steps[] | {kind, state, observation_id}]}'
```

- Without a body it looks at every kind. If one runs already, the answer is `200` with that one, so repeating is safe and needs no key. One that the station
  began by itself becomes yours, with the kinds that you named. It does the others afterwards.
- Each step is an ordinary job with a `refresh_id`, and counts against the scans of a grant. All of it takes nine.
- A step that gives way ends as `cancelled` with `made_way`, and is done again later. No other job ends that way.
  Meanwhile the radio has `gives_way` in `GET /v1/receivers`: it is as good as free.
- `DELETE /v1/refresh` ends your own. An owner can end each.
- `moved: true` says that the station is somewhere else now, and `PUT /v1/admin/refresh` with `every_seconds` how often it looks by itself.
  Both need `manage`, because they change the lists for everyone. The latest change wins, there or in the settings file.

```sh
curl -s -X PUT -H "Authorization: Bearer $MANAGER_SECRET" -H "Content-Type: application/json" $AETHERRF/v1/admin/refresh -d '{"every_seconds":3600}'
```

The [events](specs/CONTRACT.md#events-and-cursors) `refresh.changed` and `station.moved` tell of these two changes, never of a place.

## For agents

| Tool | Use |
| --- | --- |
| `aetherrf_read_refresh` | “Anything new?”, “more traffic than usual?”, and how old the answers of the other tools can be. Needs `observe` |
| `aetherrf_refresh` | “Look again”, or what arrives at a new place. Needs `submit`. It returns at once, so ask the first tool until `round.state` is `done` |

The [local agent](DISCUSS.md) reads the first one. It starts none by itself, but it does when you ask, as the next part says.

## In the chat

Say “refresh”, “refresh the signals here” or “look again at everything”. The page starts it with your login, as if you had pressed **Refresh**,
and **Here now** shows how far it is. “Stop” ends it, if nothing plays or runs live on your page.

- It starts by itself only if **Let it start scans itself** is ticked. Otherwise the answer has a button.
- Your login needs `submit` and the recipes of the finder. If something is missing, or the emergency stop is on, the answer says so.
- “Anything new?” and “what is busier than usual?” start nothing. The answer comes from the last looks.
- For a single kind ask for that: “which planes are near?” looks for seconds.

A program gets this as the action `refresh` and [carries it out itself](START_FROM_A_SERVICE.md#5-let-the-local-agent-find-out-what-to-start).

Why it is like this: [the plan](plans/REFRESH.md).
