# Connect a model of your own

You can connect a model that you run yourself, with Ollama, LM Studio, vLLM or another server that offers the
same API. **The station needs none.** It observes, highlights and explains by itself, and a model that is
slow, wrong or gone delays no observation. Back to the [README](../README.md).

| | State |
| --- | --- |
| Set up a connection, choose a model from what the server offers, and test it | **Built.** Tried with Ollama 0.40.26 on Linux. LM Studio, vLLM, and a container on Windows are **not tried yet** |
| [Ask the model](DISCUSS.md) about a record or a frequency, on the first page | **Built**. It only reads and proposes. More is [planned](plans/WP11.md#part-4-the-local-agent) |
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

- **Ollama on Windows:** open **Edit environment variables for your account**, add the two variables, then quit Ollama
  from the taskbar and start it again. On Linux: `systemctl edit ollama.service`.
- A server that accepts connections from the network accepts them from everyone there, usually without a key.
  Let your firewall admit only the station's computer, or turn on a key where the server has that, as LM Studio does.
- A larger context needs more memory.

## 2. Tell the station

In a container, add one line to `.env` and run `task up`. The [network port](DEPLOYMENT.md#the-network-port) has
to be open, because the container has no network without it.

```sh
AETHERRF_MODEL_URL=http://host.docker.internal:11434/v1
# AETHERRF_MODEL_KEY=only-if-the-server-wants-one
```

You choose the model [on the page](#3-choose-a-model). To fix it here instead, add `AETHERRF_MODEL_NAME`.

**Which address?** In a container, `127.0.0.1` is the container itself.

| The model runs on | Use |
| --- | --- |
| The computer that runs the container, with Docker Desktop | `host.docker.internal` |
| The same, with Rancher Desktop | `host.docker.internal`, which [its makers name](https://docs.rancherdesktop.io/faq/) for this. On Windows the firewall may need a rule, and that page has one. **Not tried yet** with this station. Otherwise use that computer's address in your network |
| The same, with Docker on Linux | That computer's address in your network, or of Docker's bridge, often `172.17.0.1` |
| Another computer in your network | Its address, such as `192.168.1.20` |
| The computer of a station that runs without a container | `127.0.0.1` |

For several models, a longer timeout or a public address, use `agent_connections` in the configuration file. The
[configuration](CONFIGURATION.md#models-of-your-own) has every setting. The page cannot change an address or a key,
so that a stolen login cannot send your records elsewhere.

## 3. Choose a model

Open **Settings**, **Models** and press **Show its models**. The station asks the server, and lists what it offers with
those that suit best first. **Use this model** keeps your choice and tests it, which loads the model into memory.

| Shown | Means |
| --- | --- |
| Memory in use | What it takes now, and how much of that is on the graphics card. Known **only while it is loaded**, so also after a test. LM Studio and vLLM do not report it |
| Size on disk | Its files. As a rule it needs more memory than this, and nothing here is an estimate |
| Context | How many [tokens](#tokens-and-context) the server gives it, and the most that it supports |
| Can look things up | Whether it supports tools |
| Technical details | Parameters, quantization, family, license and more |

| Badge | `suits` | Means |
| --- | --- | --- |
| Fits | `good` | It can look things up and has enough context, says the server |
| Limited | `limited` | Usable, with the reason and what to do |
| Does not fit | `unsuitable` | It answers no questions, or the server passes them on to the internet, as Ollama does with its cloud models |
| Test finds out | `unknown` | The server does not say enough |

These are the words of the server, and the station cannot check them. What it left out is shown as not reported.
Ollama says the most. LM Studio says it through its own API since version 0.4, and older versions list only names. vLLM
says the context and little else.

Your choice survives a restart. It ends when someone changes the model in the configuration: the latest change wins.
Over the API, `MANAGER_SECRET` is the secret of a [login](CLIENTS.md) with `manage`, and `model` is the name of the
connection from `.env`:

<!-- sample, prints "test-model" -->
```sh
AUTH="Authorization: Bearer $MANAGER_SECRET"
OFFERS=$(curl -s -X POST -H "$AUTH" $AETHERRF/v1/admin/connections/model/models)
jq '{state, server, not_reported}' <<<"$OFFERS"
jq '.models[] | {name, suits, remarks, memory_bytes, disk_bytes, context_tokens, context_tokens_max, can_use_tools}' <<<"$OFFERS"

NAME=$(jq -r '.models[0].name' <<<"$OFFERS")
curl -s -X PUT -H "$AUTH" -d "{\"name\":\"$NAME\"}" $AETHERRF/v1/admin/connections/model/model | jq -r .model
```

Asking is a `POST` because it connects to the server. If that fails, the answer has `state: failed` and a `problem`
with one of the [reasons](#what-the-reasons-mean) below. Each entry has a `kind`, which is `model` today. Ignore kinds
that you do not know.

### Tokens and context

A model reads and writes in **tokens**, which are short words or parts of words. Its **context** is how many of them it
can keep in mind at once. All of this has to fit into it together:

- your question, and the earlier ones with their answers;
- what the station tells it: the instructions, the record, and everything it looks up;
- its own thoughts, if it thinks first, and its answer.

About **16,000 tokens** are enough for a record. More is slower and needs more memory. Two numbers are easily mixed up:

| | Example |
| --- | --- |
| What the model supports | 40,960 |
| What the server gives it, **which is what counts** | 4,096, until you set `OLLAMA_CONTEXT_LENGTH` |

If a text does not fit, a server refuses it or leaves a part out, and an answer without that part can be wrong. That is
why the test sends a long text and looks at how much was read. Only the test and your questions use tokens. Each
[answer](DISCUSS.md#on-the-page) says how many it took, and how full the context is.

## 4. Test it

Choosing a model on the page tests it. To do it again, press **Test again** or **Test connection**. Over the API, with the same login:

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
| `no_model_chosen`, `model_missing` | [Choose one](#3-choose-a-model). `available_models` lists some of what the server has |
| `model_elsewhere` | The server passes questions on to the internet. Choose a model that runs on your computer |
| `tools_refused`, `no_tool_call`, `bad_arguments`, `ignored_result` | It cannot use tools well enough. Choose another or a larger model. For vLLM check the two options above |
| `small_context` | Give it a larger context where it runs |
| `not_reported` | The server does not say how much was read. Check the context there |
| `no_text`, `server_error`, `interrupted` | Try again, look at the server's log, or choose another model |

## What can leave the station

- Nothing that was recorded is sent until someone [asks](DISCUSS.md#what-the-model-gets).
- It connects only to the addresses in the configuration, and never follows a redirect to another one.
- An address counts as yours if it is on the same computer, in a private network, or in the range that VPNs such as
  Tailscale use (`100.64.0.0/10`). The address is checked at each connection, after its name was looked up.
- For anything else you have to set `allow_public: true`, and then only `https` works. Your records can show which
  cars and remotes are near you, so leave it off unless you want that.
- The key is read from an environment variable, and appears neither in the API nor in the log.
- A server in your network can itself pass questions on, as Ollama does with cloud models. The station refuses those it
  recognizes, unless `allow_public: true` is set. It can recognize them only if the server says so.
- Every login with `audit` can see the connections, and every one with `manage` can choose a model and test it. Agents can do neither.
  See the [authority matrix](specs/AUTH_MATRIX.md#operations).

Results of tests are kept in memory only, and a restart forgets them.
