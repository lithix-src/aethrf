# Ask from a service

How a program or a system of agents, such as Mycelis, uses the station's [local agent](DISCUSS.md) over the API. It gets
what a person gets on the first page: answers with sources, proposed scans, and scans that the agent starts. Back to the
[README](../README.md).

| | State |
| --- | --- |
| Asking, waiting, safe retries and scans, for any service | **Built.** Tested with a scripted model and a simulated radio |
| Mycelis using it | **Not built here, and not tried.** Mycelis needs a client for the requests below |
| The station calling the service | **Planned**, see [connections](specs/CONNECTIONS.md) |

## Which way fits

| You have | Use |
| --- | --- |
| A service that wants an answer in words, from the model that the owner connected | This page |
| Agents with a model of their own, which read and scan by themselves | [MCP](workflows/AGENTS.md), or the [API](CLIENTS.md) |
| A service that wants to start sound, television, pictures or a scan | [Start from a service](START_FROM_A_SERVICE.md) |

To show records, pictures and sound, and to notice new kinds of them: [Outputs for services](OUTPUTS.md). A system can do all of it
with one login. What the local agent says is no evidence: read the records that its sources name
before something depends on it.

## 1. Make a login

First [connect a model](MODELS.md). Then, on the page: **Agents**, choose what you have, tick **It may also ask the local
agent**, and press **Create login**. Or in a terminal, for a system that runs agents:

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name my-service --kind broker --scopes observe,discuss,submit,cancel --profiles fm_baseline
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...      # the secret it printed
```

| Scope | For |
| --- | --- |
| `observe` and `discuss` | Asking. No [level](specs/AUTH_MATRIX.md#permission-levels) includes `discuss` |
| `submit` | Letting the agent [scan](#4-let-it-scan), with the recipes in `--profiles` and no others |
| `cancel` | Cancelling its scans one by one. Stopping an answer ends them without it |

`--kind standalone` works the same, for a program without agents of its own. The agent reads with the rights of this
login and never gets more. Its agents cannot ask with a grant: your service asks for them, so it decides who may.

Is there a model, and may this login ask it? Without `discuss` in the answer, no:

<!-- sample, prints "test-model" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
curl -s -H "$AUTH" $AETHERRF/v1/me | jq -c '{kind, scopes, discuss}'
```

## 2. Ask, and wait for the answer

Send an `Idempotency-Key` of 8 to 128 characters with each question, a new one for each. If the reply is lost, send the same
request again: it answers `200` with the same discussion, and asks nothing twice. The first time it answers `202`.

<!-- sample, prints "answered" -->
```sh
ask() { curl -s -H "$AUTH" -H "Idempotency-Key: $1" "$AETHERRF/v1/discussions$2" -d "$3"; }
wait_for() {
  while ANSWER=$(curl -s -H "$AUTH" "$AETHERRF/v1/discussions/$1?wait_seconds=20"); [ "$(jq -r .state <<<"$ANSWER")" = answering ]; do :; done
}

ID=$(ask run-1-question-1 "" '{"question":"What stands out in the newest scan?","depth":"technical"}' | jq -r .id)
wait_for "$ID"
jq '.turns[-1] | {state, model, answer: ([.parts[].text] | add), proposals}' <<<"$ANSWER"
```

- `wait_seconds` is at most 20. The answer comes as soon as the model is done, or then with the state `answering`. Ask again
  until it has another state. A small model may take minutes, and 30 minutes end every answer.
- These and the numbers below are the usual [limits](LIMITS.md) of a station. Its owner can change them, and `GET /v1/limits` tells
  what holds now. If one cut the answer short, the turn has `limits_reached` with its name.
- To show the text while it is written, read without `wait_seconds` every second: `parts` grows, and `doing` says what happens.
- `about` in the first question names a record, a highlight or a frequency. [Asking](DISCUSS.md#over-the-api) has all fields.
- Keep the discussion's `id` with your own run. The station knows only which login asked, and shows every discussion of a
  login to whoever uses it. Keep your users apart yourself, or give each a login.

## 3. Check it, and go on

`parts` marks what is in no source, with the kind `not_found` or `unknown_source`. Each source has the tool and the arguments
that lead to the data. `…/sources/{number}` is exactly what the model got:

<!-- sample, prints "aetherrf_" -->
```sh
jq -c '.turns[-1].parts[] | select(.kind != "text")' <<<"$ANSWER"
jq -c '.sources[] | {number, tool, arguments}' <<<"$ANSWER"
curl -s -H "$AUTH" $AETHERRF/v1/discussions/$ID/sources/1 | jq -r .text | head -c 300
```

Normally up to 20 questions belong to one discussion, and the model knows the earlier ones:

<!-- sample, prints "2 questions" -->
```sh
ask run-1-question-2 "/$ID/questions" '{"question":"Is that usual?"}' >/dev/null
wait_for "$ID"
jq -r '"\(.turns | length) questions"' <<<"$ANSWER"
```

## 4. Let it scan

Without `operate` the agent only reads. `proposals` then lists scans that it suggests, and none of them starts. With
`"operate": true` it may start up to 3 scans for this one question, wait for them and read them. That needs `submit`.
With `"look": true` the station itself [looks first](DISCUSS.md#what-is-on-the-air-now) if the question is about now. Without it, it does not. With `"act": true` the answer to “play 98.5” has an `action`, which [your
system carries out](START_FROM_A_SERVICE.md#5-let-the-local-agent-find-out-what-to-start), also as a broker.
With `"memory": true` the agent gets [what it remembers](MEMORY.md#over-the-api) for this login, so leave it out if several people share the login.
All of these are off whenever a request does not have them, also if the page has its box ticked.

<!-- sample, prints "scans" -->
```sh
ID=$(ask run-2-question-1 "" '{"question":"Scan the FM band now. What is new?","operate":true}' | jq -r .id)
wait_for "$ID"
jq '.turns[-1] | {state, operate, scans: (.scans // [])}' <<<"$ANSWER"
curl -s -H "$AUTH" "$AETHERRF/v1/jobs?limit=5" | jq -c --arg id "$ID" '.jobs[] | select(.run_id == $id) | {id, state, observation_id}'
```

- `scans` is what was really started, whatever the answer claims. An empty list means that there was none.
- They wait in the usual queue. Jobs, records and events carry your `client_id`, the agent `local-agent` and the discussion's `id`
  as `run_id`. You read them with the same login.
- `POST /v1/discussions/{id}/stop` ends the answer and its scans.
- To carry out a proposal: a `standalone` login sends its `profile_id` and `range` to [`POST /v1/jobs`](CLIENTS.md). `may_start` says
  whether it may. For a `broker` it is always false, because a broker never scans itself: it gives an agent
  [a grant](CLIENTS.md) and that one does.

Delete a discussion when you no longer need it. Otherwise it goes after
[the time that the owner set](DISCUSS.md#who-may-ask-and-what-is-kept):

<!-- sample, prints "204" -->
```sh
curl -s -o /dev/null -w '%{http_code}\n' -X DELETE -H "$AUTH" $AETHERRF/v1/discussions/$ID
```

## When it says no

Decide by the status, the `code` and the `reason`, and never by the text in `detail`:

| Answer | `reason` | Try again? |
| --- | --- | --- |
| `409 invalid_state` | `model_busy` | Yes, after some seconds and with the same key. It answers one question at a time, for everyone |
| `409 invalid_state` | `no_model` | Only when the owner has chosen a model, or without `connection` |
| `409 invalid_state` | `discussion_full` | No, it has all the questions that the limit allows. Start another discussion |
| `409 invalid_state` | `still_answering` | Wait for the answer or stop it, then delete |
| `409 idempotency_conflict` | | No. This key was used for something else |
| `403 forbidden` | | No. The login lacks `discuss`, or `submit` for `operate` |
| `401 unauthenticated` | | No. The owner ended the login |
| `404 not_found` | | No. It was deleted, or belongs to another login |

A question that was accepted can still end without an answer. Then its `state` is `failed` or `stopped`, with
[a reason and advice](DISCUSS.md#when-there-is-no-answer).

A service on another computer needs [an encrypted way to the station](CLIENTS.md#1-open-the-port). Why it is built this way:
[the plan](plans/WP5-SERVICE.md).
