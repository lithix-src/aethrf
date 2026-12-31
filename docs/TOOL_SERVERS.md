# Tools of your own

The [local agent](DISCUSS.md) can work with programs of yours while it answers: an MCP server, a home automation, a database with a web
address, a script that you wrote. It can look things up there, and do things there after your click. **Everything is off until an
owner connects a server and turns its tools on.** Back to the [README](../README.md).

**State: built.** Tested with made-up servers, and with MCP's own example server in its newer and its older form and behind a bridge. Not
yet tried with a real model, or with a program at home.

This is for the station's own agent. For the other direction, in which your agents use the station, see [Connect and run an agent](workflows/AGENTS.md).

## On the page

1. [Connect a model](MODELS.md) first, if you have none.
2. As an owner, open **Settings**, **Models**, **Tools of your own**, and press **Connect a tool server**.
3. Give it a name, say how it is reached, and type its address. If it wants a token, type that too.
4. **Save and look at its tools** connects once and lists them. It uses none.
5. Read what each one does, and choose: **Off**, **After a click** or **By itself**.
6. Ask on the first page. The line below the question names the servers that can be used.

| How it is reached | For |
| --- | --- |
| **MCP** | A server over Streamable HTTP. Its address mostly ends with `/mcp` |
| **MCP, older form (SSE)** | A server that has only HTTP with SSE. Its address mostly ends with `/sse` |
| **Something else with web addresses** | A program that speaks no MCP. You [describe what it can do](#a-program-without-mcp) |

- **In Docker**, `localhost` is the container. A program on the same computer is at `host.docker.internal`, and has to accept connections
  from other computers (often a setting named host, `0.0.0.0`). Let your firewall admit only this computer.
- **A program without an address**, which MCP calls stdio, needs a bridge, because the station starts no programs. For example,
  [supergateway](https://github.com/supercorp-ai/supergateway) worked with the station in version 4.5.0:

  ```sh
  npx -y supergateway --stdio "npx -y @modelcontextprotocol/server-everything" --outputTransport streamableHttp --port 9000
  ```

  Then connect `http://host.docker.internal:9000/mcp` as **MCP**. A bridge gives everyone in your network what its program can do.

## After a click, or by itself

| | What happens |
| --- | --- |
| **After a click** | The answer shows the call with every value, and **Send it to …**. Press it, and exactly that is sent, once. Then **Go on with the result** lets the model use what came back |
| **By itself** | The model uses it while it answers, up to 5 times. The answer lists each call |

Choose **After a click** for whatever changes something. Whether a tool only reads is what its server says, and the station cannot check
that. `[4]↗` in an answer marks what came from there: this station did not measure it.

- **After an answer from such a tool no scan starts by itself** in that discussion, as after a [search of the
  internet](DISCUSS.md#let-it-search-the-internet). The text may come from strangers, and must not make your receiver do something.
- **A tool that changes is off again.** The station compares its description before each call, because the model follows it. The page then
  says so, and you read it and turn it on again.
- **Not known whether it was done** means that the call was sent and nothing came back within 25 seconds. The station never sends one twice.
  Look at the program itself.

## What is sent

| Setting | The model can send |
| --- | --- |
| **General words**, at first | A few words for each value, up to 120 characters. No position, and nothing long |
| **Also what was recorded** | Also long texts, positions and figures. For your own programs |

- Serial numbers, codes of remotes, tokens and the name of the station are never sent. The station checks every call and refuses it.
- A server that may get what was recorded waits for your click once something from another place is in the discussion.
- No tool is used in a discussion that knows [where we are](PLACE.md#ask-the-local-agent). Where you are is not read either after a tool answered.
- It stays on this computer and in private networks, unless you allow the internet for this server. Then it must be `https`.
- The station goes only to the address that you typed, and follows no redirect.
- **The token** goes only there. No answer, log, record or model gets it. It is in the file `tool-keys.json` next to the journal, which
  only the station can read. A [backup](DEPLOYMENT.md#data) holds it too. With another address it is forgotten.
- Only owners' questions can use a server, unless you turn on **For everyone who may ask**. Others then see what it answers.

At most 10 servers, and 16 tools that are on. Fewer are better: each takes room in the memory of a small model.

## A program without MCP

Describe each request that the model may make. This is a home automation with one tool that reads and one that acts:

```json
[
  {
    "name": "read_state",
    "description": "Reads the state of one device, by its ID such as light.bench.",
    "method": "GET",
    "path": "/api/states/{id}",
    "answer_at": "/state",
    "parameters": [{ "name": "id", "in": "path", "type": "string", "required": true }]
  },
  {
    "name": "turn_on",
    "description": "Turns one light on, by its ID.",
    "method": "POST",
    "path": "/api/services/light/turn_on",
    "parameters": [{ "name": "entity_id", "in": "body", "type": "string", "required": true }]
  }
]
```

| Field | Means |
| --- | --- |
| `description` | What the model goes by: what it does, when to use it, and what comes back |
| `method`, `path` | `GET`, `POST`, `PUT`, `PATCH` or `DELETE`, and the path behind the address of the server. It can end with fixed values, such as `?format=json` |
| `parameters` | What the model fills in. `in` is `path`, `query` or `body`, and `type` is `string`, `number`, `integer` or `boolean` |
| `send_as` | How a body is sent: `json`, which is usual, or `form` for older programs |
| `fixed` | An object with values that are always in the body. The model does not see them |
| `answer_at` | The part of a JSON answer that matters, as a [JSON Pointer](https://www.rfc-editor.org/rfc/rfc6901) such as `/data/items`. Without it the model gets everything |

A token goes into `Authorization: Bearer`. If the program wants it in a header of its own, such as `X-Api-Key`, name that header.

## Over the API

Connecting a server and choosing its tools needs an owner's login. One with `audit` can see them:

<!-- login, sets OWNER_SECRET -->
```sh
task access:enroll -- --name me --kind owner
export AETHERRF=http://127.0.0.1:8437
export OWNER_SECRET=...      # the secret it printed
```

Connect a program, and see its tools. For one that speaks MCP leave out `operations`, and ask it with
`POST /v1/admin/tool-servers/{tool_server}/look`:

<!-- sample, prints "off" -->
```sh
OWN="Authorization: Bearer $OWNER_SECRET"
SHED=$AETHERRF/v1/admin/tool-servers/shed
curl -s -X PUT -H "$OWN" $SHED -d '{"title":"The shed","kind":"http","url":"http://192.168.1.20:8123","token":"made-up-token",
  "operations":[{"name":"read_state","description":"Reads the state of one device, by its ID.","method":"GET","path":"/api/states/{id}",
    "parameters":[{"name":"id","in":"path","type":"string","required":true}]}]}' | jq -r '.tools[] | .use'
```

Turn a tool on: `ask` is after a click, and `itself` by itself. Tools that you do not name are off. This is
`PUT /v1/admin/tool-servers/{tool_server}/tools`:

<!-- sample, prints "read_state is ask" -->
```sh
curl -s -X PUT -H "$OWN" $SHED/tools -d '{"tools":[{"name":"read_state","use":"ask"}]}' | jq -r '.tools[] | "\(.name) is \(.use)"'
```

`GET /v1/me` names the servers that a login's questions can use, in `discuss.tool_servers`:

<!-- sample, prints "The shed" -->
```sh
curl -s -H "$OWN" $AETHERRF/v1/me | jq -r '.discuss.tool_servers[]'
```

Then `calls` in an [answer](DISCUSS.md#over-the-api) has each call, with its `arguments` and `state`. Send one that is `waiting` with
`POST /v1/discussions/{id}/calls/{number}`, after a person has seen it. A source from there has `tool_server`.

<!-- sample, prints "204" -->
```sh
curl -s -o /dev/null -w '%{http_code}\n' -X DELETE -H "$OWN" $SHED
```

## When it does not work

| `reason` | What to do |
| --- | --- |
| `refused` | Start the program, let it accept connections from other computers, and check the port |
| `no_such_host` | Check the name, or use the address in numbers |
| `key_refused` | Type the token again, or name the header that it goes into |
| `not_an_api` | Check the whole address. An older server needs the older form. The station follows no redirect, so type where it leads |
| `public_address`, `not_encrypted` | Allow the internet for this server, with an `https` address |
| `bad_certificate` | It needs a valid certificate. At home, `http` works too |
| `no_answer`, `server_error` | Look at what the program says |
| `tokens_unreadable` | The file with the tokens is damaged. Delete `tool-keys.json`, start the station again, and type them again |

These are also in the [log](LOGS.md) as `tool_server_failed`. `409 invalid_state` when sending a call means that it was sent already, that
the tool is off now, or that the model is still answering.

## What it cannot do

- Sign in with OAuth. A token is needed.
- Use anything but tools: no prompts, no resources, and nothing for a server that asks back.
- Read pictures or sound that a tool returns. The model gets the text.
- Call a tool by a schedule or because of a signal. Only a question leads to a call.

Why it is built this way: [the plan](plans/WP11_TOOLS.md).
