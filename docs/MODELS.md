# Connect a model of your own

You can connect a model that you run yourself, with Ollama, LM Studio, vLLM or another server that offers the
same API. **The station needs none.** It observes, highlights and explains by itself, and a model that is
slow, wrong or gone delays no observation. Back to the [README](../README.md).

| | State |
| --- | --- |
| Find a server on the page, choose one of its models, and test it | **Built.** Tried with Ollama 0.40.26 and its default settings on Linux. On Windows with Rancher Desktop, a station in a container found the owner's Ollama and listed its models on 2026-12-28. LM Studio and vLLM are **not tried yet** |
| [Ask the model](DISCUSS.md) about a record or a frequency, on the first page | **Built**. It reads, proposes, and [looks at what is on the air](DISCUSS.md#what-is-on-the-air-now) unless you turn that off. Research is [planned](plans/WP11.md#part-4-the-local-agent) |
| Keep an answer with a record, and note which answer a scan came from | **Planned**, [part 5](plans/WP11.md#part-5-keep-it-and-follow-up) |

An agent works the other way round: it brings its own model and connects *to* the station. That is
[Connect and run an agent](workflows/AGENTS.md), and needs nothing from this page.

**In short:** open **Settings**, **Models**, press **Find my models** and pick one. Then [ask it](DISCUSS.md) on the first
page. There is no file to edit and nothing to restart. To change or disconnect it later: [manage your model](workflows/MANAGE.md#your-own-model).

## 1. Prepare the server

The model must support **tools**, because it looks things up while it answers, and read at least **16,000 tokens** at once.

| Server | What to set there |
| --- | --- |
| Ollama | Normally nothing. The station asks it for 16,384 tokens of context with each question, or for what you [set](LIMITS.md). That takes more memory than Ollama's own default, which can be 4,096 |
| LM Studio | Start its server, under **Developer**, and choose a context length of 16,384 or more when loading the model |
| vLLM | `--enable-auto-tool-choice`, the `--tool-call-parser` for your model, and `--max-model-len 16384` or more |

### If the station cannot reach it

Do this only if [step 2](#2-tell-the-station) does not find the server. Programs often accept connections from their own computer only,
and a container can count as another one.

| Server | Setting |
| --- | --- |
| Ollama on Windows | Click Ollama near the clock, open its settings, and turn on **Expose Ollama to the network** |
| Ollama on Linux | `OLLAMA_HOST=0.0.0.0` for its service, with `systemctl edit ollama.service` |
| LM Studio | **Serve on Local Network** in the settings of its server |
| vLLM | `--host 0.0.0.0` |

It then accepts everyone in your network, usually without a key. Let your firewall admit only the station's computer. With
Rancher Desktop on Windows the firewall may need a rule for the container, which [its makers
describe](https://docs.rancherdesktop.io/faq/).

## 2. Tell the station

In **Settings**, **Models**, an owner picks the program and presses **Find my models**. The station tries the addresses below at the
same time, once, and shows what each one answered. For another computer or another port, type the address. A short form
such as `192.168.1.20` is enough. In a container, the [network port](DEPLOYMENT.md#the-network-port) has to be open, because
the container has no network without it.

| Address | Leads to |
| --- | --- |
| `host.docker.internal` | The computer that runs the container, with Docker Desktop and Rancher Desktop |
| `host.rancher-desktop.internal` | The same, with Rancher Desktop |
| `127.0.0.1` | The station's own computer, if it runs without a container |
| The way out of the container's or computer's network | The computer that runs the container with Docker on Linux, or Windows from WSL |

The port is 11434 for Ollama, 1234 for LM Studio and 8000 for vLLM.

- **Use this model** keeps the address and the model, at once and also after a restart. **Use another address** and
  **Disconnect** change that later.
- Only an owner can do this, and not a login with `manage`, because your records go where the address leads. Only addresses
  in [your own network](#what-can-leave-the-station) are accepted, and without a key.

Over the API, `OWNER_SECRET` is the secret of an owner. `other` stands for a program without a usual port:

<!-- sample, prints "test-model" -->
```sh
AUTH="Authorization: Bearer $OWNER_SECRET"
curl -s -X POST -H "$AUTH" -d '{"program":"ollama"}' $AETHERRF/v1/admin/connections/search |
  jq -c '.tried[] | {url, state: .answer.state, reason: .answer.problem.reason, models: [.answer.models[].name]}'

FOUND=$(curl -s -X POST -H "$AUTH" -d '{"program":"other","url":"model.lan:11434"}' $AETHERRF/v1/admin/connections/search | jq '.tried[0]')
jq '{url, model: .answer.models[0].name}' <<<"$FOUND" |
  curl -s -X PUT -H "$AUTH" -d @- $AETHERRF/v1/admin/connections/desk | jq -r .model

curl -s -X DELETE -H "$AUTH" $AETHERRF/v1/admin/connections/desk   # Forget it again.
```

The page uses the connection with the name `model`. The API can keep up to 5. Search answers `200` also when nothing was found.

### Without the page

For a station that nobody sets up by hand, or a server that wants a key, add the address to `.env` and run `task up`:

```sh
AETHERRF_MODEL_URL=http://192.168.1.20:11434/v1
# AETHERRF_MODEL_KEY=only-if-the-server-wants-one
# AETHERRF_MODEL_NAME=to-fix-the-model-here
```

An address that an owner sets on the page takes its place, without the key, until this variable changes. For several models, a longer
timeout or a public address, use `agent_connections` in the configuration file, which the page cannot change. The
[configuration](CONFIGURATION.md#models-of-your-own) has every setting.

## 3. Choose a model

What the station found is listed with the models that suit best first, one line each: size on disk, the most context it supports, and
whether it can look things up. Click that line for the rest. A long list shows the first 6, and a button shows all. Later, **Choose another model** asks the server again. **Use this model** keeps your choice and tests it, which loads the model into memory.

| Shown | Means |
| --- | --- |
| Memory in use | What it takes now, and how much of that is on the graphics card. Known **only while it is loaded**, so also after a test. LM Studio and vLLM do not report it |
| Size on disk | Its files. As a rule it needs more memory than this, and nothing here is an estimate |
| Context | How many [tokens](#tokens-and-context) it gets, and the most that it supports |
| Can look things up | Whether it supports tools |
| Technical details | Parameters, quantization, family, license and more |

| Badge | `suits` | Means |
| --- | --- | --- |
| Fits the task | `good` | It can look things up and has enough context, says the server |
| Limited | `limited` | Usable, with the reason and what to do |
| Does not fit the task | `unsuitable` | It answers no questions, or the server passes them on to the internet, as Ollama does with its cloud models |
| Test finds out | `unknown` | The server does not say enough |

These are the words of the server, and the station cannot check them. What it left out is shown as not reported.
Ollama says the most. LM Studio says it through its own API since version 0.4, and older versions list only names. vLLM
says the context and little else.

**Will it run on my graphics card?** No badge says that, because the station does not know the card. As a rule of thumb a model is
fast if its size on disk plus a few GB for the context fit into the card's memory. After a test, **Memory in use** shows how
much of it is really there.

**Yes** under **Can look things up** is the server's word too. The test asks the model to use a tool with a made-up number and to answer
with that number, and names it if this fails. Some models, such as qwen2.5-coder by several reports, write the call as text
instead. The station understands that if the text is nothing but the call.

Your choice survives a restart. It ends when someone changes the model in the configuration: the latest change wins.
Over the API, `MANAGER_SECRET` is the secret of a [login](CLIENTS.md) with `manage`, and `model` is the name of the
connection from the page or `.env`:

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
| What it gets, **which is what counts** | 16,384 from Ollama, because the station asks for it. You can [ask for more](LIMITS.md). From others, what you set there |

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
| `no_such_host` | The name in the address leads nowhere. See [the addresses](#2-tell-the-station) |
| `refused` | Nothing listens there. Is the server running, is the port right, and does it [accept connections](#if-the-station-cannot-reach-it) from other computers? |
| `no_answer` | A firewall, a wrong address, or a model that is slower than `timeout` |
| `public_address`, `not_encrypted` | It is outside of your network. That needs `allow_public: true` and `https` |
| `bad_certificate` | Use the name that the certificate was made for |
| `key_missing`, `key_refused` | The variable with the key is not set where the station starts, or the server does not accept the key |
| `not_an_api` | The address normally ends in `/v1` |
| `no_model_chosen`, `model_missing` | [Choose one](#3-choose-a-model). `available_models` lists some of what the server has |
| `model_elsewhere` | The server passes questions on to the internet. Choose a model that runs on your computer |
| `tools_refused`, `no_tool_call`, `bad_arguments`, `ignored_result` | It cannot use tools well enough. Choose another or a larger model. For vLLM check the two options above |
| `small_context` | Give it a larger context where it runs. With Ollama, choose a model that supports more |
| `not_reported` | The server does not say how much was read. Check the context there |
| `no_text`, `server_error`, `interrupted` | Try again, look at the server's log, or choose another model |

## What can leave the station

- Nothing that was recorded is sent until someone [asks](DISCUSS.md#what-the-model-gets).
- It connects only to the address that an owner or the configuration set, to the usual ones when an owner searches, and never follows a redirect to another one.
- An address counts as yours if it is on the same computer, in a private network, or in the range that VPNs such as
  Tailscale use (`100.64.0.0/10`). The address is checked at each connection, after its name was looked up.
- For anything else you have to set `allow_public: true` in the configuration file, and then only `https` works. Your records can show which
  cars and remotes are near you, so leave it off unless you want that.
- The key is read from an environment variable, and appears neither in the API nor in the log.
- A server in your network can itself pass questions on, as Ollama does with cloud models. The station refuses those it
  recognizes, unless `allow_public: true` is set. It can recognize them only if the server says so.
- Every login with `audit` can see the connections, and every one with `manage` can choose a model and test it. Agents can do neither.
  See the [authority matrix](specs/AUTH_MATRIX.md#operations).

Results of tests are kept in memory only, and a restart forgets them.
