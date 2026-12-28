# Set up a model server

A model runs in a program of its own, a **server**, and the station asks it over the network. This page has the settings for
each usual server, a way to check it without the station, and what to do when they do not find each other. With the server
ready, [connect it](MODELS.md#2-tell-the-station) and [ask it something](ASK_SAMPLES.md). Back to the [README](../README.md).

| Server | State |
| --- | --- |
| [Ollama on Windows](#ollama-on-windows) | A station in a container found it and listed its models. Answers were **not tried yet** there |
| [Ollama on Linux or in WSL](#ollama-on-linux-or-in-wsl) | Answers were tried with 0.40.26 on Linux. In WSL **not tried yet** |
| [llama.cpp](#any-other-server) | Tested as **Ready** on Linux on 2026-12-28, with a key, and it answered one question right. That was the `llama-server` that comes with Ollama 0.40.26 |
| [LM Studio](#lm-studio), [vLLM](#vllm) | The station supports them, and tests use made-up servers that answer like them. **Not tried yet** with the real ones. Their settings here come from their own documentation, read on 2026-12-28 |

Every server needs the same three things:

1. **It can be reached from the station.** Most accept only their own computer at first, and a container can count as another
   one.
2. **The model can use tools**, because it looks things up while it answers.
3. **It reads at least 16,384 tokens at once**, its [context](MODELS.md#tokens-and-context).

| Server | Address on its own computer | From the station in a container on that computer |
| --- | --- | --- |
| Ollama | `http://127.0.0.1:11434/v1` | `http://host.docker.internal:11434/v1` |
| LM Studio | `http://127.0.0.1:1234/v1` | `http://host.docker.internal:1234/v1` |
| vLLM | `http://127.0.0.1:8000/v1` | `http://host.docker.internal:8000/v1` |
| On another computer | | Its address in your network, such as `http://192.168.1.20:11434/v1` |

You rarely type these: **Find my models** tries [all the usual ones](MODELS.md#2-tell-the-station).

## Ollama on Windows

1. Install it from [ollama.com](https://ollama.com/download), and get a model that can use tools. In PowerShell:

   ```sh
   ollama pull qwen3.5:9b
   ```

2. In the station, open **Settings**, **Models**, choose Ollama and press **Find my models**. If it is found, pick the model.
   That is all. The station asks Ollama for enough context by itself.
3. If it is not found, click Ollama near the clock, open its settings and turn on **Expose Ollama to the network**. Then
   search again. Instead of the switch you can set the variable `OLLAMA_HOST` to `0.0.0.0` for your Windows account. Quit
   Ollama and start it again after that.
4. Still not found? Windows' firewall may block the container. See [when they do not find each
   other](#when-they-do-not-find-each-other).

After a question, look at how much of the model is on the graphics card:

```sh
ollama ps
```

`100% GPU` under **PROCESSOR** is what you want. A split such as `30%/70% CPU/GPU` means that it does not fit, and is much
slower. Choose a smaller model, or close what else uses the card.

Ollama unloads a model that nobody used for 5 minutes, so the first question after a pause takes longer. `OLLAMA_KEEP_ALIVE`,
set like `OLLAMA_HOST`, changes that: `1h` keeps it for an hour.

## Ollama on Linux or in WSL

If the station runs without a container on the same computer, nothing has to be set. For a container or another computer,
Ollama has to accept other addresses. When it runs as a service, open its settings with `sudo systemctl edit ollama.service`
and add:

```ini
[Service]
Environment="OLLAMA_HOST=0.0.0.0:11434"
```

```sh
sudo systemctl daemon-reload
sudo systemctl restart ollama
```

Started by hand it is `OLLAMA_HOST=0.0.0.0:11434 ollama serve`. If Ollama runs on Windows *and* in WSL, both want port 11434.
Use only one of them, normally the one on Windows.

## LM Studio

1. Download a model that is marked for tool use.
2. Load it with a context length of 16,384 or more. The station cannot set this for LM Studio, and a smaller one is the usual
   cause of `small_context`.
3. Under **Developer**, start the server. For a station in a container or on another computer turn on **Serve on Local
   Network**.

The same without the window, with the name that LM Studio shows for the model:

```sh
lms load qwen/qwen3.5-9b --context-length=16384
lms server start --port 1234
```

If you turned on **Require Authentication**, the station needs [the key](#a-server-that-wants-a-key).

## vLLM

vLLM gives a model tools only if it is told to, and each family of models needs its own parser. For Qwen3.5:

```sh
vllm serve Qwen/Qwen3.5-9B --host 0.0.0.0 --port 8000 --max-model-len 16384 \
  --reasoning-parser qwen3 --enable-auto-tool-choice --tool-call-parser qwen3_coder
```

| Option | Without it |
| --- | --- |
| `--enable-auto-tool-choice` and `--tool-call-parser` | The station's test ends with `tools_refused` or `no_tool_call` |
| `--reasoning-parser` | The model's thoughts can end up in the answer |
| `--max-model-len 16384` or more | It takes what the model supports, which may not fit into the card's memory |

Other models: `llama3_json` for Llama 3.1, `openai` for gpt-oss. [vLLM's own
list](https://docs.vllm.ai/en/stable/features/tool_calling/) has the rest.

## Any other server

It works if it offers the API of OpenAI: `GET /v1/models`, and `POST /v1/chat/completions` with `tools` and `stream`. On the
page choose **Another** and type its address with the port. An example is the server of
[llama.cpp](https://github.com/ggml-org/llama.cpp):

```sh
llama-server -m model.gguf --alias my-model --jinja --ctx-size 16384 --host 0.0.0.0 --port 8080 --api-key choose-one
```

`--jinja` makes tools work, and `--alias` is the name that the station shows. Leave out `--api-key` to connect it on the
page.

## A server that wants a key

The page connects only servers without a key. With one, put it in the station's `.env` and run `task up`:

```sh
AETHERRF_MODEL_URL=http://host.docker.internal:8080/v1
AETHERRF_MODEL_KEY=choose-one
```

The model can then be chosen on the page, as usual. An address that was chosen on the page before is replaced. [More about
this](MODELS.md#without-the-page).

## Check it without the station

These two requests are what the station needs. Run them on the server's computer first. If they fail there, the station
cannot work either. With a key add `-H "Authorization: Bearer choose-one"`.

```sh
SERVER=http://127.0.0.1:11434
curl -s $SERVER/v1/models | jq -r '.data[].id'
```

This should print the names of your models. Then ask one to use a tool:

```sh
curl -s $SERVER/v1/chat/completions -H 'Content-Type: application/json' -d '{
  "model": "qwen3.5:9b",
  "messages": [{"role": "user", "content": "What is the level at 100.7 MHz? Use the tool."}],
  "tools": [{"type": "function", "function": {
    "name": "read_level",
    "description": "Reads the level of a frequency",
    "parameters": {"type": "object", "properties": {"mhz": {"type": "number"}}, "required": ["mhz"]}}}]
}' | jq '.choices[0].message | {content, tool_calls}'
```

| You see | Means |
| --- | --- |
| `tool_calls` with `read_level` and `100.7` | It works |
| `tool_calls` is `null`, and text comes instead | The model cannot use tools, or the server was not told to: see [vLLM](#vllm) and `--jinja` |
| An error that names tools | The same |

The station's own [test](MODELS.md#4-test-it) does this too, and also checks how much text the model really reads.

## When they do not find each other

Work from the server outwards, and stop at the first step that fails:

1. **On the server's computer**, does the first request [above](#check-it-without-the-station) answer? If not, the server is
   not running, or on another port.
2. **From another computer or from WSL**, does it answer at the server's address, such as
   `http://192.168.1.20:11434/v1/models`? If not, the server accepts only its own computer, or a firewall blocks it.
3. **From the station**, what does **Find my models** say about each address? The words in brackets below are the `reason` in
   the API. [All of them](MODELS.md#what-the-reasons-mean).

| What it says | Usual cause |
| --- | --- |
| Nothing accepts connections there (`refused`), at every address | The server is not running, or accepts only its own computer |
| No answer came in time (`no_answer`) | A firewall drops the connection. On Windows, let the server's program through for private networks. [Rancher Desktop's makers](https://docs.rancherdesktop.io/faq/) describe a rule for its containers |
| No such name (`no_such_host`) for `host.docker.internal`, and nothing else works | This container system does not know the name. Type the computer's address |
| Found, and then the test says `small_context` | [LM Studio](#lm-studio), [vLLM](#vllm) and llama.cpp get their context where the model is loaded |
| Found, and the test ends with `no_answer` | The model was too slow. A [longer `timeout`](CONFIGURATION.md#models-of-your-own) needs the configuration file, and a smaller model does not |
| It answered yesterday and is `refused` today | The server does not start with the computer, or its address changed |

A server that is open to your network usually asks for no key, so everyone in that network can use it. Let your firewall
admit only the station's computer, and never open the port to the internet.
