# Connect and run an agent

How to let an AI agent use the station through the Model Context Protocol (MCP), and how the
agent should work once it has a task. Back to the [README](../../README.md).

The station never needs an agent. Agents get the same permissions as any other program, and
the station checks every call. The exact rules are in the [MCP contract](../specs/MCP.md).

| You are | Read |
| --- | --- |
| An owner who wants to connect one | [1](#1-turn-mcp-on), [2](#2-give-the-agent-a-login), [3](#3-connect-the-client), [7](#7-let-an-agent-run-the-station) |
| An agent with a task | [4](#4-work-through-a-task), [5](#5-handle-a-refusal) |
| Building a system that runs agents, such as Soma | [6](#6-run-many-agents), then the rest |

The `curl` samples need `jq`. The project's tests [run them](DEVELOP.md#documents-and-samples)
against a simulated station.

## The short way: the page

Open **Agents** in the [web page](../UI.md#agents). It asks what you have, turns agent access on, makes the
login, gives you the setup to paste, and says when the agent has connected. The steps below are the
same without the page, and explain each part. Once it is connected: [manage it](MANAGE.md#agents-from-outside).

**You have a model, for example in Ollama?** A model answers and calls nobody. The station connects to
it: [Connect a model](../MODELS.md). It needs no login and none of this. Only a program that runs the
model as an agent, such as LM Studio, connects to the station.

## 1. Turn MCP on

It is off until you turn it on, in one of these ways:

| Setup | Do this |
| --- | --- |
| Any, on the page | **Agents**, then **Turn on agent access**. No restart |
| Docker | Put `AETHERRF_MCP=true` in `.env`, then `task up` |
| Without Docker | Set `mcp.enabled: true` and `network.listen` in the [configuration](../CONFIGURATION.md#agents-mcp) |
| Just trying | `task demo`. MCP is on there, at `http://127.0.0.1:8438/mcp` |

Over the API, only an owner's login can do it. It can do everything, so revoke it when you are done:

<!-- login, sets OWNER_SECRET -->
```sh
task access:enroll -- --name my-setup --kind owner
export AETHERRF=http://127.0.0.1:8437
export OWNER_SECRET=...      # the secret it printed
```

<!-- sample, prints "mcp" -->
```sh
curl -s -X PUT $AETHERRF/v1/admin/agent-access -H "Authorization: Bearer $OWNER_SECRET" -d '{"mcp":true}'
```

The latest change wins, whether it was made on the page or in the configuration.

The address is that of the web page with `/mcp` at the end: `http://127.0.0.1:8437/mcp`. It
answers on this computer only. For an agent elsewhere, use
[a tunnel or TLS](../CLIENTS.md#1-open-the-port).

## 2. Give the agent a login

Choose the lowest level that its task needs. For [step 4](#4-work-through-a-task) that is `operate`,
because it requests scans:

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name my-agent --kind standalone --level operate --profiles fm_baseline,finder
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...      # the secret it printed
```

| Level | The agent can |
| --- | --- |
| `read` | See everything that was measured |
| `operate` | Also request scans, and cancel its own |
| `manage` | Also change schedules and recipes, and see what everyone did |
| `full` | Also change gains for one scan |

`--profiles` names the recipes that it may scan with, and `finder` all of the finder's. Without it, a
level covers every recipe of the station but not the finder's. For an agent that only reads, use
`--level read` and leave `--profiles` out.

- The secret is printed once. To change what a login may do, revoke it (`task access:revoke -- cli_…`)
  and enroll it again: a name can have only one active login.
- For the demo, use its page instead: Agents. Its address is
  `http://127.0.0.1:8438`.
- If one system runs many agents, enroll that system as a `broker`: see [step 6](#6-run-many-agents).

## 3. Connect the client

The client sends the secret as a header. Keep it in an environment variable, and out of files
that you share. The samples use `AETHERRF` and `TOKEN` from step 2.

**Claude Code** (tried with version 2.1.358):

```sh
claude mcp add --transport http aetherrf $AETHERRF/mcp --header "Authorization: Bearer $TOKEN"
claude mcp list       # aetherrf: ... Connected
```

**Clients that read `mcpServers` from a JSON file**, such as Claude Code's `.mcp.json`. The
client fills in the variable, so the file holds no secret:

```json
{
  "mcpServers": {
    "aetherrf": {
      "type": "http",
      "url": "http://127.0.0.1:8437/mcp",
      "headers": { "Authorization": "Bearer ${TOKEN}" }
    }
  }
}
```

**LM Studio**: the Program tab, Install, Edit mcp.json. It takes the same file without `type`, and **VS Code**
calls the list `servers` in `.vscode/mcp.json`. The page writes both for you, with the secret in it. They
follow the documentation of these programs and are **not tried yet**.

**Python**, with the official SDK (`pip install mcp`, tried with version 2.4.1):

```python
import asyncio, os
import httpx2
from mcp import Client
from mcp.client.streamable_http import streamable_http_client

async def main():
    login = {"Authorization": "Bearer " + os.environ["TOKEN"]}
    async with httpx2.AsyncClient(headers=login) as http:
        async with Client(streamable_http_client(os.environ["AETHERRF"] + "/mcp", http_client=http)) as station:
            status = await station.call_tool("aetherrf_get_status", {})
            print(status.structured_content["receiver"])

asyncio.run(main())
```

**Anything else**: it needs Streamable HTTP and a way to set a header. A client that can only
log in through OAuth cannot connect.

**No client at all.** This function calls a tool, and the samples below use it:

<!-- sample, prints "aetherrf_submit_scan" -->
```sh
mcp() {   # mcp METHOD PARAMS
  curl -s $AETHERRF/mcp -H "Authorization: Bearer $TOKEN" \
    -H "Content-Type: application/json" -H "Accept: application/json, text/event-stream" \
    -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"$1\",\"params\":$2}"
}
tool() {  # tool NAME ARGUMENTS
  mcp tools/call "{\"name\":\"$1\",\"arguments\":$2}" | jq .result.structuredContent
}
mcp tools/list '{}' | jq -r '.result.tools[].name'
```

The list holds only what this login may use.

## 4. Work through a task

For an agent that was asked, for example, “is anything new on the FM band?”

**First, where do I stand?** One call says whether the receiver is free, whose turn it is, what
you may do, how many scans you have left and when your access ends:

<!-- sample, prints "held_by" -->
```sh
tool aetherrf_get_status '{}'
```

`held_by` is `nobody`, `you`, `your_run`, `standing_duty`, `other` or `owner_stop`
([meaning](../specs/MCP.md#whose-turn-it-is)). At `owner_stop`, do not ask for scans.

**How is this task done well?** The [scan library](../LIBRARY.md) knows the steps, how long to listen, and what an empty
result means. Ask it with words of the task:

<!-- sample, prints "find-what-changed" -->
```sh
tool aetherrf_read_library '{"query":"what changed on the FM band"}' | jq '.methods[] | {method_id, use_when}'
tool aetherrf_read_library '{"method_id":"find-what-changed"}' | jq '.method | {steps, results}'
```

**Then read what is there.** The station watches on its own, so the answer may exist already.
Reading never uses the radio and costs no scan.

<!-- sample, prints "fm_broadcast" -->
```sh
tool aetherrf_read_observations '{"profile_id":"fm_baseline","limit":1}'
```

**Is it too old? See what a new scan costs**, then ask for one. Choose the key yourself, 8 to 128
characters and one per intention, and note it down before you call:

<!-- sample, prints "job_" -->
```sh
tool aetherrf_estimate_scan '{"profile_id":"fm_baseline"}'
JOB=$(tool aetherrf_submit_scan '{"profile_id":"fm_baseline","idempotency_key":"task-7-scan-1"}' | jq -r .job.job_id)
echo $JOB
```

No reply? Make the same call with the same key. It never scans twice.

**Wait with one call** instead of asking again and again. It returns when the scan ends, or
after 20 seconds:

<!-- sample, prints "succeeded" -->
```sh
tool aetherrf_read_jobs "{\"job_id\":\"$JOB\",\"wait_seconds\":20}"
```

If it still waits, call again. If it is `expired`, the receiver was busy for too long and no
scan happened.

**Read the highlights** of a record first: what stands out, how it is known and what does not follow
([passing them on](../HIGHLIGHTS.md#as-an-agent)). What is strongest and where to look closer: `aetherrf_read_snapshot` ([how](../SNAPSHOT.md)).
A picture for the person: `aetherrf_show_visual` gives a [link](../VISUALS.md#as-an-agent), `aetherrf_set_dashboard_view` [arranges the first page](../DASHBOARD.md#as-an-agent), `aetherrf_describe_page` says [what the page can do](../ON_THE_PAGE.md#from-a-program), and `aetherrf_list_outputs` [all forms and new ones](../OUTPUTS.md). How far away and in which direction: `aetherrf_read_surroundings` ([with care](../PLACE.md#as-an-agent)). What phones and other sources found: `aetherrf_read_mesh` ([how](../MESH.md#as-an-agent)).

<!-- sample, prints "cannot_tell" -->
```sh
OBS=$(tool aetherrf_read_jobs "{\"job_id\":\"$JOB\"}" | jq -r '.jobs[0].observation_id')
tool aetherrf_read_observations "{\"observation_id\":\"$OBS\"}" | jq '.observations[0].highlights[] | {weight, plain, cannot_tell}'
```

**Ask what changed**, instead of comparing numbers yourself:

<!-- sample, prints "state" -->
```sh
tool aetherrf_read_changes "{\"observation_id\":\"$OBS\"}"
```

**Look up what you are asked about.** Do not answer from memory what a frequency is or how the station
measures. The tools say it, also when the answer is that nobody knows ([more](../LOOKUP.md#as-an-agent)):

<!-- sample, prints "can_go_wrong" -->
```sh
tool aetherrf_explain_frequency '{"frequency_hz":98500000}' | jq '{case, summary, guide}'
tool aetherrf_read_history '{"frequency_hz":98500000}' | jq '{summary, gaps_total}'
tool aetherrf_read_processing '{"id":"spectrum_sweep"}' | jq '.steps[] | {plain, can_go_wrong}'
```

**Answer honestly.** Four things that a good answer keeps apart:

- *Nothing stood out* is a scan with an empty list of signals. *Nobody was looking* is a gap:
  check `aetherrf_read_coverage` before you say that something was not there.
- `mode: simulation` is made-up data. Say so.
- A signal's type with `basis: band_plan` is likely, not certain. `basis: receiver` is no signal. Nothing says who transmitted.
- A change with `explained: false` has no known cause. Pass it on like that.

Every answer ends with `next_actions`: tools you may call now, with arguments ready to use.
They are suggestions. Stop when you can answer the question.

### Find a kind of signal

For a question such as “are there aircraft around?”, when you do not know the frequency:

<!-- sample, prints "find-aircraft-positions" -->
```sh
tool aetherrf_find_signals '{"query":"aircraft"}' | jq '.entries[] | {entry_id, reception: .reception.state, profile_id, usable}'
tool aetherrf_find_signals '{"entry_id":"aircraft-positions"}' | jq '.entries[0] | {look, when, needs, output, decoder_profile_id, decoder_usable}'
```

If an entry has a `decoder_profile_id`, a scan with it reads the messages: not only that something
is there, but which aircraft. [Read messages](../DECODERS.md#as-an-agent) shows it to the end. The same exists for [ships](../SHIPS.md#as-an-agent) and for [sensors and
remotes](../SENSORS.md#as-an-agent).

And for “what is on the air here?”. The first call lists what was received in the last hour. If
nobody has checked lately, `next_actions` offers a check, which looks once at everything:

<!-- sample, prints "active_now" -->
```sh
JOB=$(tool aetherrf_submit_scan '{"profile_id":"reception-check","idempotency_key":"task-8-check"}' | jq -r .job.job_id)
tool aetherrf_read_jobs "{\"job_id\":\"$JOB\",\"wait_seconds\":20}" | jq -r '.jobs[0].state'
tool aetherrf_find_signals '{"rank":"active_now"}' | jq '.entries[] | {title, rank, strongest_hz: .reception.strongest_hz}'
```

`reception.state: nothing` means that nothing was received with this antenna, and never that
nothing is there. What the check could not name, `look-closer` shows better, at any `range`:
[a general scan](../FINDER.md#look-closer-anywhere). To scan with these profiles, a login needs `finder` among its own:
[Allow it](../FINDER.md#allow-it).

### Follow what happens over time

Keep the cursor between runs, and you miss nothing:

<!-- sample, prints "evt_" -->
```sh
CURSOR=$(tool aetherrf_read_events '{"limit":5}' | jq -r .next_cursor)
tool aetherrf_read_events "{\"after\":\"$CURSOR\",\"limit\":5}" | jq '{next_cursor, events: [.events[].type]}'
```

Replayed events are history. Do not raise an alarm for them again.

## 5. Handle a refusal

A refused call has `isError: true` and says what to do. `retry` is all you need to branch on:

<!-- sample, prints "fix_arguments" -->
```sh
mcp tools/call '{"name":"aetherrf_read_observations","arguments":{"observation_id":"obs_unknown"}}' \
  | jq '.result.content[0].text | fromjson'
```

| `retry` | Do |
| --- | --- |
| `no` | Stop. Tell whoever gave you the task what is missing |
| `fix_arguments` | Correct them and call again |
| `same_arguments` | Call again exactly like this, with the same key |
| `later` | Wait. For a scan, use a new key |

HTTP `401` means that your access has ended. Do not retry. To find out why a scan or the station failed: [`aetherrf_read_logs`](../LOGS.md#as-an-agent).

## 6. Run many agents

For a system that starts agents: enroll it once as a broker, and give each run a grant of its
own. Mycelis with Soma is one example, and nothing here is special to it.

<!-- login, sets BROKER_SECRET -->
```sh
task access:enroll -- --name my-agents --kind broker --level operate
export BROKER_SECRET=...     # the secret it printed
```

**When a run starts**, mint a grant with only what this task needs. Minting is an API call and
not a tool, so that the token does not pass through a model:

<!-- sample, prints "active" -->
```sh
GRANT=$(curl -s $AETHERRF/v1/grants \
  -H "Authorization: Bearer $BROKER_SECRET" -H "Idempotency-Key: run-42-scout" \
  -d '{"agent_id":"scout","team_id":"rf","run_id":"run-42","scopes":["observe","submit","cancel"],
       "profiles":["fm_baseline"],"ttl_seconds":900,"max_jobs":2}')
echo "$GRANT" | jq 'del(.token)'
```

**Connect the agent** with the grant's token as its `Authorization` header. It sees its own
limits:

<!-- sample, prints "scans_left" -->
```sh
TOKEN=$(echo "$GRANT" | jq -r .token)
tool aetherrf_get_status '{}' | jq .you
```

What it does carries `scout`, `rf` and `run-42`, in the journal and on the web page. Agents of
one run see each other's scans, and `held_by: your_run` tells them to wait instead of asking for
the same thing.

**When the run ends**, revoke the grant. That cancels its waiting scans, stops a running one,
and ends its access at once:

<!-- sample, prints "revoked" -->
```sh
curl -s -X POST $AETHERRF/v1/grants/$(echo "$GRANT" | jq -r .id)/revoke \
  -H "Authorization: Bearer $BROKER_SECRET" | jq '{id, state}'
```

A broker reads with its own login. It cannot submit scans itself.

## 7. Let an agent run the station

Only for a system that you trust with the schedule: it decides what the receiver watches. It can
read how long records are kept, and only you can [change that](OPERATE.md#decide-what-is-kept).

<!-- login, sets MANAGER_SECRET -->
```sh
task access:enroll -- --name soma --kind broker --level full
export MANAGER_SECRET=...    # the secret it printed
```

It then has nine more tools, such as setting a duty. They act for the system itself. Its
agents cannot get them, because a grant cannot hold `audit` or `manage`.

<!-- sample, prints "removed" -->
```sh
TOKEN=$MANAGER_SECRET
tool aetherrf_read_settings '{}' | jq .retention
tool aetherrf_set_duty '{"duty_id":"fm-often","profile_id":"fm_baseline","cadence_seconds":600}'
tool aetherrf_remove_duty '{"duty_id":"fm-often"}'
```

Every change is an event that names the client. Enrolling clients and the emergency stop stay
with you. To end everything a client holds: `task access:revoke -- cli_…`.

## When it does not connect

| You see | Do |
| --- | --- |
| `404` | MCP is off. See [step 1](#1-turn-mcp-on) |
| The page still says “Waiting” | The program has not used the login since the station started. Many connect only after a restart |
| Connection refused | The port is closed: [open it](../CLIENTS.md#1-open-the-port) |
| `401` | The secret is wrong, revoked or expired. Check that the variable is set where the client runs |
| `403` | The request came from a web page. Those cannot use MCP |
| A tool is missing | The login's scopes do not include it. The [list](../specs/MCP.md#tools) says which one it needs. [Enroll it again](#2-give-the-agent-a-login) with that |
| `forbidden` for a recipe | It is not among the login's `--profiles`. [Enroll it again](#2-give-the-agent-a-login) with it |
| `rate_limited` | More than 120 calls a minute. Wait with `wait_seconds` |

## What is not built

Connections *from* the station to an agent system are [planned](../specs/CONNECTIONS.md), and so are changes on Mycelis's
side. What an agent concludes can [stay with the record](../INTERPRETATIONS.md#as-an-agent). A model such as one in Ollama is not an agent and needs no
login: [set it up](../MODELS.md) on the page, and [ask it](../DISCUSS.md) there, or [from a service](../ASK_FROM_A_SERVICE.md).
