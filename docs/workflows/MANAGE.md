# Manage agents and your own model

Who has access, what they may do, and how to change or end it. For the owner. Back to the [README](../../README.md).

Two things are easily mixed up, and each is managed in its own place:

| | An agent from outside | Your own model, the local agent |
| --- | --- | --- |
| What it is | A program that connects **to** the station, such as Claude Code or Mycelis | A model that the station connects **to**, such as one in Ollama |
| What lets it in | A login that you make | The address that you set. It has no login |
| On the page | **Agents**, and Settings, **Access & agents** | Settings, **Models** |
| What it may do | What its [level](../specs/AUTH_MATRIX.md#permission-levels) says, up to scans and schedules | Read what the person who asks may read, and propose scans. For a question about now up to 4 scans start by themselves, unless [the box next to it is unticked](#let-your-model-scan-or-not) |
| Set it up | [Connect and run an agent](AGENTS.md) | [Connect a model](../MODELS.md), then [ask it](../DISCUSS.md) |

The station needs neither, and works on when either is gone.

## In short

| You want to | Outside agent | Your own model |
| --- | --- | --- |
| Add one | Agents: turn access on, **Create login**, copy the setup | Settings, Models: **Find my models**, **Use this model** |
| See whether it works | Agents: **Last used** | **Test again** |
| Change it | [Make a new login](#change-what-an-agent-may-do) | **Choose another model**, **Use another address** |
| End one | **Revoke** in its row | **Disconnect** |
| Close the door for all | Agents: **Turn off** | The same **Disconnect**: the page uses one |
| See what it did | [Queue, Records and events](#see-what-an-agent-did) | Station: **Earlier discussions**. Its scans have the agent `local-agent` |
| Stop its scans | **Emergency stop**, or **Revoke** | **Stop**, while it answers |

Only an owner can add, change and end access. `task ui` prints a link that signs you in as one, and `task phone:link` does it
[for a phone](../PHONE.md), where all of this works too. A login with `manage` may
choose which model of the connected server is used and test it, and nothing else here.

For the samples, make an owner's login, and one for an agent. `task access:revoke -- cli_…` ends them when you are done:

<!-- login, sets OWNER_SECRET -->
```sh
task access:enroll -- --name my-setup --kind owner
export AETHERRF=http://127.0.0.1:8437
export OWNER_SECRET=...      # the secret it printed
```

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name my-agent --kind standalone --level read
export TOKEN=...             # the secret it printed
```

## Agents from outside

### See who has access

**Page:** Agents lists the logins of agents and programs. Settings, Access & agents also has yours and the grants.

<!-- sample, prints "my-agent" -->
```sh
AUTH="Authorization: Bearer $OWNER_SECRET"
curl -s -H "$AUTH" $AETHERRF/v1/admin/clients |
  jq -c '.clients[] | select(.state == "active") | {id, name, kind, level, scopes, last_used_at}'
```

Without the network: `task access:list`. No `last_used_at` means that it was not used since the station started, and not
that it never was. Revoke what nobody needs.

### Change what an agent may do

A login cannot be changed, so that nothing gains rights unnoticed. Replace it. On the page, press **Revoke** in its row,
create a login with the same name, and paste the new setup into the program. The same over the API:

<!-- sample, prints "operate" -->
```sh
OLD=$(curl -s -H "$AUTH" $AETHERRF/v1/admin/clients | jq -r '.clients[] | select(.name == "my-agent" and .state == "active") | .id')
curl -s -X POST -H "$AUTH" $AETHERRF/v1/admin/clients/$OLD/revoke | jq -c '{name, state}'
NEW=$(curl -s -H "$AUTH" $AETHERRF/v1/admin/clients \
  -d '{"name":"my-agent","kind":"standalone","level":"operate","profiles":["fm_baseline","finder"]}')
jq -c '{id, name, level, profiles}' <<<"$NEW"
export TOKEN=$(jq -r .secret <<<"$NEW")      # shown only this once
```

Do the same if a secret was lost or may have been seen by others. [Which level?](AGENTS.md#2-give-the-agent-a-login)

### End access

| How | Ends | Keeps |
| --- | --- | --- |
| **Revoke** a login | That login at once, its scans, and every grant that it gave to its agents | What it recorded. Other logins |
| **Revoke** a grant, in Settings, Access & agents | One agent of a system, in one run, with its scans | The system and its other agents |
| **Turn off** agent access | The MCP connection of every agent | The logins. They can still use the API, and scans that were already asked for still run |
| **Emergency stop** | The running scan, whoever asked for it. New ones are declined and waiting ones do not start until you release it | All access. Agents can still read |

So to be rid of an agent, revoke its login. Turning access off is a pause. This one turns it off and on again:

<!-- sample, prints "Agents are refused" -->
```sh
switch() { curl -s -X PUT -H "$AUTH" -d "{\"mcp\":$1}" $AETHERRF/v1/admin/agent-access; }
switch false
curl -s --fail -X POST $AETHERRF/mcp -H "Authorization: Bearer $TOKEN" > /dev/null || echo "Agents are refused"     # 404
switch true
```

Grants end by themselves. To see them and end one early:

<!-- sample, prints "grants" -->
```sh
curl -s -H "$AUTH" $AETHERRF/v1/admin/grants | jq '{grants: [.grants[] | select(.state == "active") | {id, agent_id, run_id, expires_at}]}'
# curl -s -X POST -H "$AUTH" $AETHERRF/v1/grants/ID/revoke
```

### See what an agent did

**Page:** the bar at the top and Queue show who asked for each scan, and a record says it too. Over the API, every event of
one login, with changes to schedules and recipes among them:

<!-- sample, prints "client.enrolled" -->
```sh
ID=$(jq -r .id <<<"$NEW")
curl -s -H "$AUTH" "$AETHERRF/v1/events?limit=500" |
  jq -r --arg id "$ID" '.events[] | select(.client_id == $id) | "\(.occurred_at) \(.type)"'
```

Reading is not recorded, apart from **Last used**. A long history has several pages: go on with `after`, as in
[Keep up with events](USE.md#keep-up-with-events).

## Your own model

**Page:** Settings, Models has all of it, and works at once, without a file or a restart.

- **Which one is used, and is it well?** The card has the model, its address and the result of the last test. Open **What was
  tested** for each check. A restart
  forgets the result, not the model. **Test again** measures anew.
- **How much may it do?** Settings, Limits sets how often it looks things up and scans, how long it writes and how much context it
  gets, by the size of your computer: [Limits](../LIMITS.md). Only an owner can change it.
- **Choose another model** asks the server what it has now, for example after you installed one there. Your choice is tested.
- **Use another address** is for a model that moved to another computer.
- **Disconnect** forgets the address and the choice. Discussions stay for their 30 days. An address in `.env` comes back, so
  remove `AETHERRF_MODEL_URL` there too and run `task up`. One from the configuration file can be removed only there.
- **Who may ask it?** Owners. For someone else, make a login [with `discuss`](../DISCUSS.md#who-may-ask-and-what-is-kept).
- **Let Mycelis or another service ask it:** tick **It may also ask the local agent** when you make its login under Agents. [The
  steps for the service](../ASK_FROM_A_SERVICE.md).
- **Delete what was said:** Station, **Earlier discussions**.

Over the API. This sets an address, looks at it and forgets it again. `model` is the connection that the page uses:

<!-- sample, prints "chosen" -->
```sh
curl -s -X PUT -H "$AUTH" -d '{"url":"http://model.lan:11434/v1","model":"test-model"}' $AETHERRF/v1/admin/connections/model > /dev/null
curl -s -H "$AUTH" $AETHERRF/v1/admin/connections | jq -c '.connections[] | {name, url, url_source, model}'
curl -s -X DELETE -H "$AUTH" $AETHERRF/v1/admin/connections/model
```

### Let your model scan, or not

**Page:** Station, **Let it start scans itself** next to the question. It starts ticked, each browser remembers its own
choice, and it counts for the questions that you ask with it. Untick it to go back to proposals.
[What it can do then](../DISCUSS.md#let-it-scan).

**For everyone:** Settings, **Models**, **Look at what is on the air**. Turned off, the box starts unticked for whoever has not
chosen. Over the API, with a login that has `manage`:

<!-- sample, prints "false" -->
```sh
curl -s -X PUT -H "$AUTH" -d '{"advanced_rf_controls":false,"agent_looks_live":false}' $AETHERRF/v1/admin/ui-settings | jq .agent_looks_live
```

That is a default and no lock. Someone else's login has the checkbox only if it has `discuss` and `submit`, so make
one without `submit` for a person whose questions must never start a scan.

An answer that scans works under a grant of its own, which ends after 30 minutes at the latest. These are the events of
all its scans and grants, also those of the past:

<!-- sample, prints "local_agent" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/events?limit=500" |
  jq '{local_agent: [.events[] | select(.agent_id == "local-agent") | {occurred_at, type, run_id, observation_id}]}'
```

`run_id` is the discussion. An empty list means that these events have no scan of it.

### See what your agent remembers

**Page:** Station, **What Maxwell remembers** at the end of the chat. Correct or delete your notes there. [Memory](../MEMORY.md) has the requests
for it. You cannot see the notes of other logins. Revoking a login deletes its notes.

[Choose a model](../MODELS.md#3-choose-a-model) and [test it](../MODELS.md#4-test-it) have the other requests.

## When something is wrong

| You see | Do |
| --- | --- |
| An agent gets `401` | Its login was revoked, or the secret is wrong. Make a new one |
| An agent gets `404` | Agent access is off |
| Any other trouble with an agent | [When it does not connect](AGENTS.md#when-it-does-not-connect) |
| **Find my models** finds nothing | [Set up the server](../MODEL_SERVERS.md#when-they-do-not-find-each-other), step by step |
| The model answers badly | Ask [so that it works](../ASK_SAMPLES.md#ask-so-that-it-works), or [try another one](../MODEL_TRIAL.md) |
| The model does not answer | **Test again** names the first problem. [What each reason means](../MODELS.md#what-the-reasons-mean) |
| Your model scans when you did not want it to | Press **Stop** while it answers, and untick **Let it start scans itself**. For everyone: Settings, **Models**, **Look at what is on the air** |
| An agent scans too much | Revoke its login, or press **Emergency stop** first. Give it `read`, or a grant with a small `max_jobs` |
| You lost a phone that was signed in | Revoke its login `phone-…` under Settings, **Access & agents** |
| You lost your own way in | `task ui` on the station's computer. It works without any login |
