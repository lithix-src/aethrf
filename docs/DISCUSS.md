# Ask the local agent

A [model of your own](MODELS.md) can answer questions about what the station recorded, what a frequency is for, and how
a reading came about, in plain or technical words. On the page it is called the **local agent**. **The station needs
none**: without one everything else works as before. Back to the [README](../README.md).

| | State |
| --- | --- |
| Ask on the **Station** page, over the API, [from a service](ASK_FROM_A_SERVICE.md), and see the sources and the tokens of each answer | **Built.** [What a real model did](ASK_SAMPLES.md) with sample questions, once each |
| [Look at what is on the air first](#what-is-on-the-air-now), from the live view or with a scan | **Built.** Tested with a scripted model and receiver, and with a real `qwen3.5:9b` on simulated data. **Not yet with a radio** |
| [Let it start scans itself](#let-it-scan), with a checkbox next to the question | **Built.** Tested with a scripted model and receiver. With simulated data a real `qwen3.5:9b` [scanned when asked to](ASK_SAMPLES.md#look-now). Not tried with a radio |
| [Have it play, watch, stop or open something](#play-watch-stop-open) on the page | **Built.** Tested with a scripted model and receiver, and with a real `qwen3.5:9b` on simulated data. **Not yet with a radio** |
| [Stations by name, “louder”, and questions about what is on the page](ON_THE_PAGE.md) | **Built.** Tested with a scripted model and receiver |
| [Have it arrange the first page](DASHBOARD.md), and reset it | **Built.** Tested with a scripted model |
| [Ask where we are](PLACE.md#ask-the-local-agent), and how far something or [someone](PEOPLE.md#ask-the-local-agent) is | **Built.** Tested with a scripted model |
| [What it remembers](MEMORY.md): your notes, what happened lately and earlier discussions, also after a restart | **Built.** Tested with a scripted model |
| Show a source on the page | **Built** |
| An answer that [has the fitting visual in it](VISUALS.md#on-the-page), or the player | **Built.** Tested with a scripted model. A real one [showed the map](ASK_SAMPLES.md#what-was-recorded) when asked for it |
| [Let it search the internet](#let-it-search-the-internet): Wikipedia without a token, Brave Search with one | **Built.** Tested with made-up answers of both, and **not yet with the real ones** |
| [Let it use tools of your own](TOOL_SERVERS.md): MCP servers and other programs | **Built.** Tested with made-up servers and MCP's own example server. **Not yet with a real model** |
| [Ask from a record, a highlight or a frequency](#about-one-thing) on the page | **Built** |
| [Keep an answer with its record](INTERPRETATIONS.md), and approve the scan that it recommends | **Built.** Tested with a scripted model and receiver |

## On the page

1. [Connect a model](MODELS.md), and choose it under **Settings**, **Models**. Its test should end as **Ready**.
2. Open **Station**. Type a question under **Ask Maxwell**, which is the [name of your agent](VOICE.md#the-name-of-your-agent) until you change it, or pick one of the examples, and press **Ask**.
   [Sample questions](ASK_SAMPLES.md) shows which ones work, and what a good answer has in it.
3. Choose **Plain** or **Technical** for the next answer. It changes the words and not the facts.
4. Ask again in the same discussion, up to 20 times. **New discussion** starts afresh, and **Earlier discussions** has the
   last ones, to open or delete.

In the question box, **↑** brings back earlier questions and **↓** goes forward again to what you were typing. Change one if you like, and
press Enter to ask it. In a question of several lines the arrows move the cursor first. Of earlier discussions you get the first question,
and all of one that you open. This browser keeps none of them: a deleted discussion takes its questions with it.

The chat is the large block at the top of the page, a window of one size, and what is said scrolls inside of it. **Fold away** makes it a
bar at the bottom, and the panels get its room. The bar opens over the page when you use it, **Close** makes it a bar again, and **Keep it
on the page** brings the large one back. This browser remembers which one you left. Far down the page, **Back to the chat** leads up again.

What the agent shows opens in the chat, under the words of its answer: a [visual](VISUALS.md), or the player for what you asked to hear or to
see. It stays there while you go on asking. **Larger, on the page** draws a visual below the chat as well, **Close it** ends it, and **Show it
here** in the answer brings it back. A player ends when another one opens. A visual never uses the receiver.

**Show on the page**, next to a source about a record, a recipe or a frequency, draws that below the chat: the spectrum and the waterfall, or
the visual that fits. A line there says so, and **Back to the latest** ends it. What no stored scan covers is not drawn.

You can look at other screens meanwhile, and the answer goes on. **Stop** ends it and keeps what was written.

| In an answer | Means |
| --- | --- |
| `[2]` | It comes from source 2. Press it to see exactly what the model got, with a link to the data |
| A marked figure | It is in none of the sources. The model worked it out, knows it from elsewhere or made it up |
| A crossed-out number | There is no such source, so ignore it |
| **It proposes a scan** | Nothing was started. **Start this scan** asks the receiver, as **Scan once** does. Ask for a general scan, and it proposes [where to look closer](FINDER.md#look-closer-anywhere) |
| Read 4,200 tokens and wrote 310 | What [this answer](MODELS.md#tokens-and-context) took. Each lookup is a request of its own and reads everything again |
| Its context is 28% full | How much of the model's memory the discussion needs at its end. Near 100%, start a new one |

### What is on the air now

Ask “What is on the air right now?” or “What are the strongest signals besides Wi-Fi?”. The station then looks **before** the
model answers, so that this works with a small model too:

1. If a live view is open that you may see, it takes what that shows for 5 seconds, starts nothing and leaves it running.
2. Otherwise it makes the scan that fits: messages for aircraft and ships, a closer look for a frequency such as “433.92 MHz”, the
   finder's scan for FM radio, weather radio and Wi-Fi, and from 1 MHz to 6 GHz for everything else.
3. The [visual that fits](VISUALS.md) the new record appears on the page, such as a map for aircraft.
4. After a scan of everything it also listens shortly for aircraft (20 s), ships (60 s) and sensors at 433.92 MHz (45 s), because a scan
   rarely meets their short messages. With the scan that takes about two and a half minutes. A question about the **strongest** or
   **unknown** signals leads to closer looks at up to two places instead.
5. The model gets each look [measured, judged and ranked](SNAPSHOT.md), with how often earlier scans had the signal, and says what
   was found, one line for each kind, and who was heard of aircraft, ships and sensors, or that none was.

| A line above the answer | Means |
| --- | --- |
| From the live view | What the receiver got at that time |
| From a new scan for this question | The scans are listed below it, each with its record. It names what the station could not listen for |
| From older records, without a new look | Why not, such as an unticked box, no receiver or the emergency stop |

The station writes that line, not the model. Without permission to scan it proposes the look, and **Start this scan** makes it.
Questions about the past, such as “what was heard yesterday”, and about how something works never use the receiver. The
station decides that by the words, so it can be wrong: then say “scan now”, or untick the box.

A short reading misses more than a [long one](DECODERS.md): a ship at anchor speaks every 3 minutes. So “none heard” never means that
none is there.

**To turn the default off**, an owner or a login with `manage` uses Settings, **Models**, **Look at what is on the air**. The box
then starts unticked for everyone who has not chosen next to the question. It allows nothing by itself.

### Play, watch, stop, open

Say it as you would to a person. The station recognizes these by the words and does them at once, before the model answers. What
it does not recognize, the model can still do with a tool of its own.

| Say, for example | What happens |
| --- | --- |
| “play 90.3”, “let me hear that station”, “play the strongest FM station” | The player opens on the page and plays the station live. **That station** is the last one in this discussion |
| “watch channel 25”, “record channel 25”, “put on the TV” | The [television](TELEVISION.md) player, or a recording in it. The number is the one on the air, 2 to 36. Without one, it takes the strongest channel of the last day |
| “play the last recording”, “play the recording of 90.3” | The player with the recorded sound or video. It uses no receiver |
| “record 90.3” | A timed recording, then the player. It counts as a scan |
| “go live”, “show me 98 MHz live” | The levels as they come in |
| “show me the planes live”, or ships, or sensors | Who is heard, and for aircraft and ships the map |
| “look for pictures from the space station” | The [pictures](PICTURES.md) as they arrive, on 437.55 MHz unless you name 145.8 MHz. The station does not know when it passes |
| “connect us to KQED”, “watch 9.1”, “next station” | A station [by its name or number](ON_THE_PAGE.md#connect-to-a-station) |
| “louder”, “mute”, “pause”, “full screen”, “record this” | Changes [what plays](ON_THE_PAGE.md#change-what-plays) on this page. Muting leaves the receiver on |
| “show me the waterfall of 98.5 for the last 6 hours” | That [visual](ON_THE_PAGE.md#see-a-signal), from the records |
| “what am I looking at?”, “what is this?” | [What is on your page](ON_THE_PAGE.md#ask-about-what-you-see), looked up first |
| “refresh”, “look again at everything” | [Looks again](REFRESH.md#in-the-chat) at everything that arrives here, for about 3 minutes. It counts as nine scans |
| “stop” | Ends what plays or runs live on this page, or else the refresh that it started. A live session is kept as a record, as with **Stop** |
| “open the settings”, or records, history, the queue and others | A button to that page |
| “show me the situation board”, “put the planes next to the FM band” | The first page [changes](DASHBOARD.md), for everyone who has it open. The second one takes the model. Your login needs `arrange`, which owners have |
| “previous view”, “reset the view” | One step back, or the usual page |
| “remember that the antenna is on the balcony”, “forget …”, “what do you remember?” | Keeps a note, deletes it, or lists them: [its memory](MEMORY.md) |
| “what can you do?” | What this station can do now, and what it cannot, with the reason |

- What uses the receiver starts by itself only if **Let it start scans itself** is ticked. Otherwise the answer has a button for it. The
  switch on the card **Receiver** is the same one.
- It is your session, with your login. **Stop** ends it, and so does closing the page. The model gets no right to hold the receiver.
- Only [FM radio and NOAA weather radio](BANDS.md) have sound, and only television channels have a picture. For anything else the agent gives the reason from the band table.
- Browsers play sound only after a click. Pressing **Ask** is one. If yours wants another, the player says so and has **Turn sound on**.
- Schedules, recipes, settings, logins, how long records are kept and the emergency stop stay with you. It can lead to their pages.

### About one thing

A question can be about one thing from the start. The model then gets that first, and the page offers questions that fit.

| Where | How |
| --- | --- |
| A record | Each has its own **Ask Maxwell**, under what stands out. **Earlier discussions** there are those about this record |
| A highlight | **Discuss it**, below the highlight |
| A frequency | Pick a signal on the first page and press **Ask about 98.5 MHz**, or open its history and press **Ask about it** |

Nothing is asked until you press **Ask** or one of the questions. **About** says what the next question is about, with a button
to take that back. Each begins a new discussion. Without a model none of this is shown.
A record also comes with its [snapshot](SNAPSHOT.md), so that the model gets what stands out in it and where to look closer.
To have something [played or shown live](#play-watch-stop-open), ask on the first page: a record has no player for it.

### Let it scan

**Let it start scans itself**, next to the question, starts ticked unless that switch is off. This browser remembers what
you choose, and only a login that may scan has the box. The model can then also start a scan while it answers, wait for it, and read what it measured.

- Ask for one in plain words, such as “scan everything now” or “try again with a new scan”. If the model then starts none,
  the station reminds it once. If the station refuses the scan, the model gets the reason.
- Up to 3 scans for each question, unless you [set another limit](LIMITS.md), after up to 4 that the station made by itself for its look, with the recipes that you may use yourself, in the usual queue. Duties keep their turn.
- Each appears in the bar, the queue and the record with the agent `local-agent` and the discussion as its run.
- The page and `scans` say what it really started. Small models can claim a scan that never was: the smallest Qwen3 did so in a
  trial with a real Ollama, and the page then says that there was none.
- **Stop** ends the answer and its scans. So do the emergency stop, revoking its grant under Access & agents, and the end of
  your login.
- With the box ticked it can also [play or go live](#play-watch-stop-open) on your page. It cannot touch schedules, settings, retention, logins or the emergency stop.
- Text that strangers sent, such as a ship's name, could mislead it into a scan or a live view that you did not mean. That is all it could do.

### Let it search the internet

The station knows what it measured, and not everything about every kind of signal. An owner can let the local agent look
that up. **It is off until then**, and nothing leaves the station.

1. Open **Settings**, **Models**, and there **Searching the internet**. Turn on **Wikipedia**. It needs no token.
2. For the whole internet, put a token of [Brave Search](https://api-dashboard.search.brave.com) into `.env` as
   `AETHERRF_BRAVE_TOKEN`, run `task up`, and turn on **Brave Search** there too. Brave charges for searches beyond its free credit.
3. Ask, for example, “What is ACARS?”. The model decides whether it searches, up to 3 times for each answer.

| | |
| --- | --- |
| What leaves | Up to 120 characters that the model wrote, the name and version of this program, and your internet address, as with every web page |
| What never leaves | Records, and anything that looks like a position, serial number or code, or that names this station. The station checks each search and refuses it |
| What ends it | A discussion in which [our place](PLACE.md) was read searches nothing |
| What can still tell something | The words themselves. A search for a ship's name hints at what you receive |
| What you see | Each search in the answer, word for word, also if it failed, with a link to do it yourself |
| `[3]↗` | It comes from the internet. This station did not measure it, and nobody checked it |

- **After a search nothing starts by itself**, for the rest of that discussion and also with the checkbox ticked. Scans, the
  station's own look at what is on the air, and [players and live views](#play-watch-stop-open) wait for a click. Strangers write
  on the internet, and nothing there can make your receiver do something.
- What Wikipedia said stays with the discussion. What Brave found does not, because its
  [terms](https://api-dashboard.search.brave.com/terms-of-service) do not allow that: later you see the search and not the result.
- The [Signal Identification Wiki](https://www.sigidwiki.com) names signals very well. We found no permission for programs to read it, so
  the station links to it and does not read it. No other site is read, and no search page is scraped.
- The token is in no answer, log or record, and the model never gets it.

**An answer is no evidence.** The marks catch invented numbers, and cannot tell whether a sentence is right. What counts
is in the records.

### Let it use tools of your own

An owner can connect [MCP servers and other programs](TOOL_SERVERS.md). The model then looks things up there, or proposes to do something
there, which waits for your click. All of it is off at first.

### Keep an answer

**Keep with this record** below an answer stores a copy next to the record, marked “Not evidence”. It stays when the discussion goes, and
everyone who may read the record can read it. [Keep what someone made of a record](INTERPRETATIONS.md) has the rest.

## What the model gets

- With each question, a short list of what this station can do now: what it can play and read, whether the program, the receiver and
  your login allow it, which visuals there are, and what only you can do. The station makes it from its own tables, so it is current.
- For a question about now, [the look](#what-is-on-the-air-now) instead of the older records below.
- The question, the discussion so far, and the record or frequency that it is about. If it is about none, the station's
  status, a list of its two newest records, the newest one each in which aircraft, ships or sensors and remotes were heard, with
  who it was, and the [signals over all bands](LOOKUP.md#which-signals-are-strongest), with one line for each kind.
- What it looks up, with the [reading tools](specs/MCP.md#tools) of every agent and **the rights of the person who asks**.
- The [log](LOGS.md), so it can say why something failed. Without `audit` that is only a part of it.
- For a question about a record that asks for a `look`, also its [snapshot](SNAPSHOT.md).
- Never a code of a [remote](SENSORS.md#what-is-never-shown), a key, a login's secret or raw samples.
- Names of ships, callsigns and notes come from strangers. They are passed on marked as data. A model can still be
  misled by them, and then it can only say something wrong, because it cannot act, or [scan](#let-it-scan) if you allowed that.

- Times in your time zone, which the browser tells the station with each question. Over the API it is `time_zone`, an IANA
  name, and UTC without it. The station does not keep it. The model can tell roughly where you are from it.

A model can end without writing anything, although it read and thought. The station then asks it once more, and a last time
without lookups and, with Ollama, without thinking first. If there is still no answer, the page says what the server told.
A lookup that a model wrote into its text or at the end of its thoughts is done all the same. What it thought is shown nowhere.
Marks for bold text, headings and code are taken out of answers.

One answer has up to 10 lookups and 3 proposals, 2 more requests if it said nothing, and at most 30 minutes. These are the
usual values, and an owner can [change them](LIMITS.md). If a limit cut an answer short, the answer says which one, what was left
out and where to change it. Over the API that is `limits_reached`. A model that cannot use tools
gets a little more at the start and answers from that, and the answer says so. One question is answered at a time.
The receiver and the duties never wait for it.

## Who may ask, and what is kept

Owners may. Another login needs `observe` and the scope `discuss`, which is in no [level](specs/AUTH_MATRIX.md#permission-levels),
because it uses the owner's computer. Agents cannot have it. Everyone sees their own discussions, and owners see all.

Discussions are kept apart from the records, for 30 days after their last question. `retention.discussions` in the
[configuration](CONFIGURATION.md#retention) changes that. [Notes](MEMORY.md) that you asked it to remember stay until you delete them. The [log](LOGS.md) and the events never contain a question. If the login
ends while the model answers, that answer is thrown away.

You can also [say the question](VOICE.md) and hear a short answer. The same rules hold.

## Over the API

For a program or a system of agents, [Ask from a service](ASK_FROM_A_SERVICE.md) goes further: safe retries, waiting, and when to
try again.

Create a login once. It is enough for the samples here, and with `submit` it could also start what is proposed:

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name my-questions --kind standalone --scopes observe,discuss --profiles fm_baseline
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...      # the secret it printed
```

Is there a model, and may this login ask it? Without `discuss` in the answer, no:

<!-- sample, prints "test-model" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
curl -s -H "$AUTH" $AETHERRF/v1/me | jq -r '.discuss.connections[].model'
```

Ask about the newest record, and read the discussion until it is answered. Without `about` it is about the station.
`about` can also have a `frequency_hz`, or a `highlight_id` with its record:

<!-- sample, prints "answered" -->
```sh
OBS=$(curl -s -H "$AUTH" "$AETHERRF/v1/observations?limit=1" | jq -r '.observations[0].id')
ID=$(curl -s -H "$AUTH" $AETHERRF/v1/discussions \
  -d "{\"question\":\"What stands out here?\",\"depth\":\"plain\",\"about\":{\"observation_id\":\"$OBS\"}}" | jq -r .id)

wait_for_it() {
  while ANSWER=$(curl -s -H "$AUTH" $AETHERRF/v1/discussions/$ID); [ "$(jq -r .state <<<"$ANSWER")" = answering ]; do sleep 1; done
}
wait_for_it
jq '.turns[-1] | {state, model, answer: ([.parts[].text] | add), tokens, proposals, reason, advice}' <<<"$ANSWER"
```

`parts` are the pieces of the answer. Their `kind` is `text`, `source`, `unknown_source` or `not_found`. What the model got:

<!-- sample, prints "aetherrf_read_observations" -->
```sh
jq '.sources[] | {number, title, tool, arguments}' <<<"$ANSWER"
curl -s -H "$AUTH" $AETHERRF/v1/discussions/$ID/sources/1 | jq -r .text | head -c 300
```

Ask again, then delete it all:

<!-- sample, prints "2 questions" -->
```sh
curl -s -H "$AUTH" $AETHERRF/v1/discussions/$ID/questions -d '{"question":"Why?","depth":"technical"}' >/dev/null
wait_for_it
jq -r '"\(.turns | length) questions"' <<<"$ANSWER"
curl -s -X DELETE -H "$AUTH" $AETHERRF/v1/discussions/$ID
```

With `submit`, a login can [let the model scan](#let-it-scan) for one question: `"operate": true` next to `question`. Without
that scope the answer is `403`. `scans` in the answer names their jobs and records.

`"memory": true` gives the model [what it remembers](MEMORY.md#over-the-api) for this login.

`"look": true` makes the station [look first](#what-is-on-the-air-now), and `looked` in the answer says what came of it. The page sends it
with every question. A program that leaves it out gets no look. This login may not scan, so it gets a proposal:

<!-- sample, prints "records" -->
```sh
ID=$(curl -s -H "$AUTH" $AETHERRF/v1/discussions -d '{"question":"What is on the air right now?","look":true}' | jq -r .id)
wait_for_it
jq '.turns[-1] | {looked, proposals}' <<<"$ANSWER"
```

A program with a page of its own can send `"act": true`. The turn may then have an `action`, such as `listen` with `player` `audio` and
`frequency_hz`, or `go_live`. The station has not started anything: the program requests the live job with its own login, at once if
`starts` is true and after a click if not. Without `act` there is none, and the model says where on the page it is done. A system of agents has [an agent with a grant](START_FROM_A_SERVICE.md#5-let-the-local-agent-find-out-what-to-start) do it. The login of these samples has no `live`, so it gets none either:

<!-- sample, prints "null" -->
```sh
ID=$(curl -s -H "$AUTH" $AETHERRF/v1/discussions -d '{"question":"play 90.3","act":true}' | jq -r .id)
wait_for_it
jq '.turns[-1].action' <<<"$ANSWER"
```

An owner's login says where the model may search. An empty list turns it off, and `GET` shows what there is:

<!-- login, sets OWNER_SECRET -->
```sh
task access:enroll -- --name me --kind owner
export OWNER_SECRET=...      # the secret it printed
```

<!-- sample, prints "wikipedia" -->
```sh
OWN="Authorization: Bearer $OWNER_SECRET"
curl -s -X PUT -H "$OWN" $AETHERRF/v1/admin/research -d '{"services":["wikipedia"]}' | jq -r '.services[] | select(.on) | .id'
curl -s -X PUT -H "$OWN" $AETHERRF/v1/admin/research -d '{"services":[]}' >/dev/null
```

Then `searches` in an answer has every search, and a source from the internet has `outside`. `GET /v1/me` names the places in
`discuss.research`.

[Sample questions](ASK_SAMPLES.md#the-same-over-the-api) has requests for each kind of task.

`POST /v1/discussions/{id}/stop` ends an answer. A proposal is a `profile_id`, and a `range` if it has one, for
[`POST /v1/jobs`](CLIENTS.md), if `may_start` is true. There is no tool for discussions: an agent has a model already.

## When there is no answer

| `state` | `reason` | What to do |
| --- | --- | --- |
| `failed` | One of a [connection's test](MODELS.md#what-the-reasons-mean) | Test the model under Settings, Models |
| `failed` | `no_text` | The model wrote no answer, also when it was asked again. `detail` says whether it only thought or reached its limit. Ask in other words, or choose another one |
| `failed` | `no_answer` | It was slower than the [timeout](CONFIGURATION.md#models-of-your-own) of its connection |
| `stopped` | `stop_requested`, `station_stopped` | Ask again |
| `stopped` | `access_ended` | The login was revoked or has ended |

`409 invalid_state` when asking means that no model is chosen, that another question is being answered, or that the
discussion has as many questions as the [limit](LIMITS.md) allows, normally 20. Why it is built this way: [the plan](plans/WP11.md#part-4-the-local-agent), and
[the one for the page](plans/WP16.md).
