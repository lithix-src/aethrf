# Talk about what is on the page

The [local agent](DISCUSS.md) knows what the station's page can show and do, and what you have on yours. So you can ask for a station by
its name, for a picture of a signal, or for “louder”. Back to the [README](../README.md).

| | State |
| --- | --- |
| Stations by name, by frequency or by the number on a television | **Built.** Tested with a scripted model and receiver |
| Louder, mute, pause, full screen, recording, next station | **Built.** Tested in a browser with made-up sound |
| A visual by its name | **Built.** Tested with made-up records |
| Refresh by asking | **Built.** Tested in a browser with a made-up receiver |
| “What am I looking at?” | **Built.** Tested with a scripted model, **not yet** with a real one |
| The same description for other agents, over the API and MCP | **Built.** Tested with a scripted agent |
| Sending to a station that you are connected to | **Not built.** [Planned](plans/WP20.md) for a separate radio, and never with the HackRF |

None of this was tried with a radio yet.

## Connect to a station

| Say, for example | What happens |
| --- | --- |
| “connect us to 98.5”, “tune us to 98.5” | The station plays live, as with “play 98.5” |
| “connect us to KQED”, “play K-QED” | The same by its name. Small letters, dashes and spaces do not matter |
| “watch channel 9.1”, “watch 9-1” | That program of the television channel. It is the number that a television shows |
| “weather channel 3” | NOAA weather radio, with the numbers that weather radios use |
| “next station”, “previous channel” | The next one of the same kind that arrives here |

**Connecting means listening.** Nothing is sent. An FM or television station cannot hear you either.

**Where names come from.** Only from the [list of channels](CHANNELS.md): the name that an owner gave with the star on **Live**, or what
the station sent about itself when somebody last listened or watched. So a new station has no name until it was received once. Its
frequency always works.

- If several stations fit a name, the answer lists them and nothing opens. Say which one, such as “KQED television”.
- If none fits, it says so and lists the names it knows. It does not guess, because a model that remembers call signs names the wrong place.
- Only [FM radio, NOAA weather radio and television](BANDS.md) open, whatever a name says. Channels on which people call each other, such
  as marine or amateur radio, are never played.
- It starts by itself only if **Let it start scans itself** is ticked. Otherwise the answer has a button.

## Change what plays

These work at once and need no model to answer. They are about the player on your page.

| Say | What happens |
| --- | --- |
| “louder”, “quieter”, “set the volume to 30%” | The volume of this page |
| “mute”, “unmute” | The sound goes off and on. **The receiver goes on.** “stop” ends the session |
| “pause”, “resume” | The player waits, or goes on |
| “full screen” | The picture fills the screen. If your browser wants a click for that, the page says so |
| “record this”, “stop recording” | Records what is live. It is kept with the session's record |

If nothing plays, the answer says that.

## See a signal

- “Show me the waterfall of 98.5 for the last 6 hours”, “show the spectrum of this”, “show the level of 162.55 since yesterday”. The first two
  open at once. The third takes the model, because it names a time in another way.
- The [visual](VISUALS.md) is drawn from the records, in the chat. The receiver is not used. If no scan covers the frequency, it says so.
- To put several on the first page, ask for [panels](DASHBOARD.md).

Nothing opens on another device yet, so “play 98.5 on Nimbus” says so and [opens nothing here](MESH.md#ask-about-a-device).

## Look again at everything

“Refresh” or “look again at everything” does what the button **Refresh** does, for [everything that arrives here](REFRESH.md#in-the-chat). It says when the
station looks, not what it will find. Ask “anything new?” afterwards.

## Ask about what you see

It also knows [its own name](VOICE.md#the-name-of-your-agent), which you can change. “What am I looking at?”, “what is this signal?”, “what is playing?”. **This** is what plays, or else what is chosen or marked on the
page. The station looks that up before the model answers, so the answer has sources.

With each question the page sends which screen is open, what plays, and which visual, frequency or record is shown. These are names and
numbers and no text or picture. The station says itself what they are, uses them for this one answer, and keeps none of it.

## From a program

`GET /v1/page` needs `observe` and never uses the receiver. It says which screens, visuals and panels there are, what a person can ask for in
words, and what a program uses for the same. `now` has what the dashboard shows and which live sessions you may see:

<!-- sample, prints "uses_receiver" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
curl -s -H "$AUTH" $AETHERRF/v1/page | jq '{now, actions: [.actions[] | {name, say, uses_receiver, from_a_program}]}'
```

As an agent it is one tool. `part` keeps the answer short: `now`, `actions`, `panels` or `screens`.

<!-- sample, prints "dashboard" -->
```sh
curl -s $AETHERRF/mcp -H "$AUTH" -H "Content-Type: application/json" -H "Accept: application/json, text/event-stream" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"aetherrf_describe_page","arguments":{"part":"now"}}}' |
  jq .result.structuredContent.now
```

What one person has on their own page is known only to that page. An agent cannot read it or press a button there.

A program that draws a player of its own can use the same words. It sends `page` with the question, together with
[`act`](START_FROM_A_SERVICE.md#5-let-the-local-agent-find-out-what-to-start):

```json
{"question": "a bit louder", "act": true,
 "page": {"screen": "station", "playing": {"player": "audio", "state": "playing", "live": true, "frequency_hz": 98500000}}}
```

The answer then has an `action`, here `{"action": "control", "control": "louder", ...}`, and your program carries it out. Anything
that is not a name or an ID of the station is refused with `400`. Why it is built this way: [the plan](plans/WP21.md).
