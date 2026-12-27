# Connect a model of your own

You can connect a model that you run yourself, with Ollama, LM Studio, vLLM or another server that offers the
same API. **The station needs none.** It observes, highlights and explains by itself, and a model that is
slow, wrong or gone delays no observation. Back to the [README](../README.md).

| | State |
| --- | --- |
| Set up a connection, see it and test it | **Built.** Tried with Ollama 0.40.26 on Linux. LM Studio, vLLM, and a container on Windows are **not tried yet** |
| Ask the model about a record or a frequency, on the page | **Planned**, [part 4](plans/WP11.md#part-4-discussion). Until then the station sends the model nothing but the test |
| Keep an answer with a record, approve a scan that it proposes | **Planned**, [part 5](plans/WP11.md#part-5-keep-it-and-follow-up) |

An agent works the other way round: it brings its own model and connects *to* the station. That is
[Connect and run an agent](workflows/AGENTS.md), and needs nothing from this page.

## 1. Prepare the server

The model must support **tools**, because it looks things up while it answers, and read at least **16,000 tokens**
at once.

| Server | Address for step 2 | What to set there |
| --- | --- | --- |
| Ollama | `http://COMPUTER:11434/v1` | `OLLAMA_CONTEXT_LENGTH=16384`, because its default can be 4,096. `OLLAMA_HOST=0.0.0.0:11434` if the station runs in a container or on another computer |
| LM Studio | `http://COMPUTER:1234/v1` | Start its server, and turn on **Serve on Local Network** for the same case. Choose the context length when loading the model |
| vLLM | `http://COMPUTER:8000/v1` | `--enable-auto-tool-choice`, the `--tool-call-parser` for your model, and `--max-model-len 16384` or more |

- On Windows, set Ollama's variables under **Edit environment variables for your account**, then quit Ollama and start
  it again. On Linux: `systemctl edit ollama.service`.
- A server that accepts connections from the network accepts them from everyone there, usually without a key.
  Let your firewall admit only the station's computer, or turn on a key where the server has that, as LM Studio does.
- A larger context needs more memory.

## 2. Tell the station

In a container, add these lines to `.env` and run `task up`. The [network port](DEPLOYMENT.md#the-network-port) has
to be open, because the container has no network without it.

```sh
AETHERRF_MODEL_URL=http://host.docker.internal:11434/v1
AETHERRF_MODEL_NAME=name-of-your-model
# AETHERRF_MODEL_KEY=only-if-the-server-wants-one
```

**Which address?** In a container, `127.0.0.1` is the container itself.

| The model runs on | Use |
| --- | --- |
| The computer that runs the container, with Docker Desktop | `host.docker.internal` |
| The same, with Rancher Desktop | Try `host.docker.internal`, and else that computer's address in your network. **Nobody has checked yet** which of them works |
| The same, with Docker on Linux | That computer's address in your network, or of Docker's bridge, often `172.17.0.1` |
| Another computer in your network | Its address, such as `192.168.1.20` |
| The computer of a station that runs without a container | `127.0.0.1` |

For several models, a longer timeout or a public address, use `agent_connections` in the configuration file. The
[configuration](CONFIGURATION.md#models-of-your-own) has every setting. The page cannot change an address or a key,
so that a stolen login cannot send your records elsewhere.

## 3. Test it

Open **Settings**, **Models** and press **Test connection**. Over the API, `MANAGER_SECRET` is the secret of a
[login](CLIENTS.md) with `manage`, and `model` is the name of the connection from `.env`:

<!-- sample, prints "Ready" -->
```sh
AUTH="Authorization: Bearer $MANAGER_SECRET"
curl -s -H "$AUTH" $AETHERRF/v1/admin/connections | jq '.connections[] | {name, url, model, has_key}'

curl -s -X POST -H "$AUTH" $AETHERRF/v1/admin/connections/model/test | jq -r .test.state   # testing
while true; do
  RESULT=$(curl -s -H "$AUTH" $AETHERRF/v1/admin/connections | jq '.connections[] | select(.name == "model") | .test')
  [ "$(jq -r .state <<<"$RESULT")" = testing ] || break
  sleep 1
done
jq '{state, summary, checks: [.checks[] | {title, state, detail, advice}]}' <<<"$RESULT"
[ "$(jq -r .state <<<"$RESULT")" = ready ] && echo Ready
```

It can take minutes if the model has to be loaded first. The test sends **made-up text only**, nothing that the
station recorded, and never uses the receiver.

| `state` | Means |
| --- | --- |
| `ready` | All five checks passed. How good its answers are, only you can judge |
| `limited` | It answers, but cannot look things up, or reads too little at once |
| `failed` | It cannot be used. The first check that failed says why |

### What the reasons mean

Each check that did not pass has a `reason` for programs, a `detail`, and `advice`.

| `reason` | What to do |
| --- | --- |
| `no_such_host` | The name in the address leads nowhere. See [which address](#2-tell-the-station) |
| `refused` | Nothing listens there. Is the server running, is the port right, and does it accept connections from other computers? |
| `no_answer` | A firewall, a wrong address, or a model that is slower than `timeout` |
| `public_address`, `not_encrypted` | It is outside of your network. That needs `allow_public: true` and `https` |
| `bad_certificate` | Use the name that the certificate was made for |
| `key_missing`, `key_refused` | The variable with the key is not set where the station starts, or the server does not accept the key |
| `not_an_api` | The address normally ends in `/v1` |
| `model_missing` | `available_models` lists what the server has |
| `tools_refused`, `no_tool_call`, `bad_arguments`, `ignored_result` | It cannot use tools well enough. Choose another or a larger model. For vLLM check the two options above |
| `small_context` | Give it a larger context where it runs |
| `not_reported` | The server does not say how much was read. Check the context there |
| `no_text`, `server_error`, `interrupted` | Try again, look at the server's log, or choose another model |

## What can leave the station

- It connects only to the addresses in the configuration, and never follows a redirect to another one.
- An address counts as yours if it is on the same computer, in a private network, or in the range that VPNs such as
  Tailscale use (`100.64.0.0/10`). The address is checked at each connection, after its name was looked up.
- For anything else you have to set `allow_public: true`, and then only `https` works. Your records can show which
  cars and remotes are near you, so leave it off unless you want that.
- The key is read from an environment variable, and appears neither in the API nor in the log.
- Every login with `audit` can see the connections, and every one with `manage` can test them. Agents can do neither.
  See the [authority matrix](specs/AUTH_MATRIX.md#operations).

Results of tests are kept in memory only, and a restart forgets them.
