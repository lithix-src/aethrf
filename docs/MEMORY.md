# What the local agent remembers

Your [local agent](DISCUSS.md), Maxwell unless you [renamed it](VOICE.md#the-name-of-your-agent), begins every discussion with a short memory: what you asked it to
remember, what happened at the station lately, and what you talked about before. It is on the station's disk, so it is there after a restart
or a power cut. Back to the [README](../README.md).

**State: built.** Tested with a scripted model and radio, and in a browser. Qwen3.5 9B answered three questions from its memory
after a restart, once each, on a simulated station. **Not yet tried** with a real radio.

| It knows | From | Until |
| --- | --- | --- |
| **Your notes** | What you asked it to remember, in your own words. At most 50, of 300 characters each | You delete them |
| **What happened lately** | The station's own records of the last 7 days: outages, faults, who was heard, warnings, and what was changed | They are older than that |
| **Earlier discussions** | Your last 5 questions. If you ask about an earlier discussion, what was said there too | The discussion is deleted, by you or [after 30 days](DISCUSS.md#who-may-ask-and-what-is-kept) |

## In the chat

| Say, for example | What happens |
| --- | --- |
| “Remember that the antenna is on the balcony” | It is kept. “Keep in mind that …” and “…, remember that” work too |
| “Remember: answer in short sentences” | It gets that with every question, so it can follow it |
| “What do you remember?” | A list of your notes |
| “Forget the antenna” | The one note about it is deleted. If several fit, or none, nothing is deleted and you see which there are |
| “Did anything happen last night?” | It answers from what happened lately |
| “What did you say about the doorbell yesterday?” | It gets that discussion again, and is told to look up what matters, because an answer can be wrong or old |

The station itself does the first, third and fourth, at once and without the model. They need no exact words, but a question such as “do
you remember the ship?” keeps nothing. Under an answer, **From its memory it got** says how much of it the model was given.

## On the page

**What Maxwell remembers** is at the end of the chat on the first page. It shows your notes and what happened lately as the model gets them.
**Correct** and **Delete** are next to each note, **Remember it** adds one, and **Delete all** asks first. What is deleted is gone for good, and
no model gets it again. An answer in which it came up stays with its discussion, until you delete that too.

## What to know about it

- **It is no evidence.** What you said has no source number, and neither has what was said earlier. The records have.
- **Only you write it.** The model has no tool for it. So nothing that a ship sent, a page on the internet said or a [tool](TOOL_SERVERS.md) answered
  can become a lasting instruction. A note starts nothing either.
- **Do not write where you live, or a password.** A position and a code are refused, but the station cannot recognize an address in words.
  Notes go to your model with every question, also if you [chose one on the internet](MODELS.md).
- **It does not leave otherwise.** A [search](DISCUSS.md#let-it-search-the-internet) or a call of your own tools that repeats three words in a row of a note is not sent, unless
  you allowed that tool what the station recorded. No event and no [log](LOGS.md) has it.
- **Places stay out.** A discussion that used [where we are](PLACE.md) is never repeated. An answer with something from the internet or a tool is not
  repeated either, only its question.
- **Each login has its own.** All logins of owners share one, so your phone and your computer know the same. Revoking another login deletes its notes.
- A station that [simulates](DEPLOYMENT.md) has a memory of its own, and made-up events never get into the real one.
- With 50 long notes, those that share words with your question come first, and the model is told how many it did not get.
- It is fast because it is read by index from the [journal](ARCHITECTURE.md#durability), with nothing to load at the start: a few milliseconds with 400,000 events and 500
  discussions, on a computer in the cloud. The model then reads up to about 900 tokens more, which is most of the time that it costs.

## Over the API

A login needs `observe` and `discuss`, as for [asking](DISCUSS.md#over-the-api):

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name my-questions --kind standalone --scopes observe,discuss --profiles fm_baseline
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...      # the secret it printed
```

Add a note, correct it, and read the memory:

<!-- sample, prints "in the attic" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
NOTE=$(curl -s -H "$AUTH" $AETHERRF/v1/memory/notes -d '{"text":"The antenna is on the balcony"}' | jq -r .id)
curl -s -X PUT -H "$AUTH" $AETHERRF/v1/memory/notes/$NOTE -d '{"text":"The antenna is in the attic"}' >/dev/null
curl -s -H "$AUTH" $AETHERRF/v1/memory | jq '{notes: [.notes[].text], discussions}'
```

What happened lately needs only `observe`, and no model. No line about a kind of sender means that nobody looked for it:

<!-- sample, prints "items" -->
```sh
curl -s -H "$AUTH" $AETHERRF/v1/lately | jq '{from, items}'
```

A question gets the memory only with `"memory": true`. The page sends it always. `memory` in the answer counts what the model got:

<!-- sample, prints "notes" -->
```sh
ask() {
  ID=$(curl -s -H "$AUTH" $AETHERRF/v1/discussions -d "{\"question\":\"$1\",\"memory\":true}" | jq -r .id)
  curl -s -H "$AUTH" "$AETHERRF/v1/discussions/$ID?wait_seconds=20" | jq '.turns[-1] | {answer: ([.parts[].text] | add), by_station, memory}'
}
ask "Where is the antenna?"
```

With it, the words of the chat work too. `did` is `kept`, `forgot`, `told`, or `nothing` if the answer says why it could not:

<!-- sample, prints "forgot" -->
```sh
ask "Forget the antenna"
```

Delete all of it:

<!-- sample, prints "204" -->
```sh
curl -s -o /dev/null -w '%{http_code}\n' -X DELETE -H "$AUTH" $AETHERRF/v1/memory/notes
```

A service that asks for several people with one login should leave `memory` out, or give each person a login: they would share it.

| Answer | Why |
| --- | --- |
| `400 invalid_parameter` | The text is empty, has more than 300 characters, or looks like a position or a code |
| `404 not_found` | No such note of this login |
| `409 invalid_state` | There are 50 notes already |

The contract is in [`api/paths/memory.yaml`](../api/paths/memory.yaml), and the reasons in the [plan](plans/WP25.md).
