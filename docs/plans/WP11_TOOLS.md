# Tool servers of your own

A part of [work package 11](WP11.md#research-outside-the-station). The owner wants to register MCP servers and other services, also
custom ones that can be reached in only one particular way, and have the local agent work with them.
**State: built.** [How to use it](../TOOL_SERVERS.md). Scenario [BM](../specs/SCENARIOS_MORE.md#bm-tools-of-your-own).

## What it is

An owner registers a **tool server**: an address with tools that the [local agent](../DISCUSS.md) can use while it answers. The station is
the client. It is the other direction of [MCP](../specs/MCP.md), with which agents use the station.

| Kind | For | How the station learns its tools |
| --- | --- | --- |
| `mcp` | An MCP server over Streamable HTTP | It asks, when an owner presses the button |
| `mcp_sse` | An MCP server that only has the older HTTP with SSE | The same |
| `http` | Any program with web addresses: a home automation, a database, a script of one's own | The owner describes each request: address, values, what to read of the answer |

An MCP server that is a program without an address (stdio) needs a bridge that gives it one, because the station
[starts no programs](../specs/HARDWARE_ADAPTER.md) but those of its receiver.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| Who registers? | Owners only, on the page or over the API | What people ask, and with it what was recorded, can go there. The same rule as for the address of a model |
| Which tools can be used? | None, until the owner turns each one on. **After a click** or **by itself** | A server may offer 50 tools, of which one deletes something. Whether one only reads is a claim of the server, so the page shows it and the owner decides |
| What is a click for? | The model proposes the call with all its values. The person sees them and presses the button. Then exactly that is sent, once | A tool can do things in the world. Text of strangers reaches the model |
| And a server that changes its tools? | A tool that differs from what the owner saw is off until they look again. The station compares before every call | A description is an instruction to the model. It must not change behind the owner's back |
| What can be sent? | General words, like a search of the internet. The owner can allow **what was recorded** for a server: long texts, positions, figures | Another program at home may need them. A stranger's server does not |
| What is never sent? | Serial numbers, codes, tokens and logins, to nobody | Nothing needs them |
| Where can it be? | This computer and private networks. On the internet only if the owner allows it for this server, and then encrypted. No redirect is followed | As for models |
| The token? | Typed on the page, never shown again, in a file beside the journal that only the station can read, and forgotten when the address changes | The owner does not want to edit files. A token must not follow to another address |
| Whose questions? | Those of owners. A switch opens a server to everyone who may ask | What the server gives can be private, and other services ask the local agent too |
| After an answer from such a server? | Nothing starts by itself in that discussion, as after a search. A server that gets what was recorded waits for a click once something from elsewhere is in the discussion | Text from one place must not make the station carry data to another |
| How many? | 10 servers, 16 tools turned on, 5 calls for one answer | Each tool takes room that a small model lacks |

## What it does not do

- It signs in with a token, not with OAuth.
- It uses the tools of a server, and none of its prompts, resources or questions back.
- It passes no tool on to agents that connect over MCP. They have their own.
- A call has 25 seconds. If a server takes longer, the page says that it is not known whether it was done. Nothing is sent twice.
- No tool starts by schedule or by a signal. Only a question leads to a call.
