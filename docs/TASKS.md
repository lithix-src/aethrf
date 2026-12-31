# Tasks

[Task](https://taskfile.dev) runs the project's chores. It is one small program that works
the same on Windows, Linux and macOS. Back to the [README](../README.md).

## Install it

| System | Command |
| --- | --- |
| Windows | `winget install Task.Task` |
| Linux and WSL, with snap | `sudo snap install task --classic` |
| macOS | `brew install go-task` |
| Anywhere with Go | `go install github.com/go-task/task/v3/cmd/task@latest` |

[Other ways](https://taskfile.dev/installation/). On Windows, run the project's tasks
inside WSL, so install Task there.

Run `task` to list everything.

### `No matches.` or another surprise

Taskwarrior, a to-do list program, also installs a command named `task`. If `task up` or
`task usb:check` answers `No matches.`, or offers to create `~/.taskrc`, you are running
that one. Ask which it is:

```sh
command -v task
task --help | head -n 2      # ours says: Usage: task [flags...] [task...]
```

`task --version` alone can mislead, because both programs print a bare number.

If you do not use Taskwarrior, remove it (`sudo apt remove taskwarrior`), install Task
with a command from the table, and open a new shell. To keep both, install Task and call
it by its full path, or give it an alias such as `alias gtask=/snap/bin/task`.

## How it is organized

`Taskfile.yml` holds the shortcuts. Each file in `taskfiles/` manages one thing and works
by itself.

| Group | Manages | Needs |
| --- | --- | --- |
| `branch:` | List the [branches](RELEASES.md#branches), and delete the merged ones | Git |
| `code:` | Format, lint, test and compile the Go code | Go 1.27. The first `lint` also fetches the linter, which takes a minute or so |
| `config:` | Create and check the station's settings | Go for `config:check` |
| `docs:` | Write the documents that come from the code, and run the samples in them | Go 1.27, and `curl` and `jq` for samples |
| `gh:` | Use GitHub with [a login of its own for each account](workflows/GITHUB.md) | The GitHub CLI |
| `image:` | Build and check the container image, clean up after earlier ones, and test its receiving program | Docker |
| `install:` | Check the [install scripts](INSTALL.md) | Docker |
| `release:` | Join the notes, then check, publish and lock a [version](RELEASES.md) | Git, and what `task check` needs |
| `station:` | Start, stop, hold, watch and back up the station | Docker |
| `access:` | List, enroll and revoke network clients | Docker, and a running station |
| `phone:` | Let your phone [reach the station](PHONE.md), sign it in, and print a code for the app | Docker, and Tailscale for `phone:tailscale` |
| `root:` | Turn [root](ROOT.md) on, see it, and reset it | Docker, and a running station |
| `voice:` | Let the station [hear and speak](VOICE.md), as the page does too, and test the program for it | Docker, and a running station; a C compiler for `voice:test` |
| `ui:` | Sign in to the web page, and test it in a browser | Docker for `sign-in`; Go and Node.js for the rest |
| `demo:` | Run a second, simulated station that needs no radio | Docker, and Python 3 and Ollama for `try-model` |
| `usb:` | Connect the HackRF, and check the connection | Docker for `check`, usbipd for the rest |

Tasks name what they depend on, and Task runs independent ones at the same time:

```
up ──> station:up ──┬──> config:init      (skipped if the files exist)
                    ├──> image:build      (copies the config in; reuses unchanged layers)
                    ├──> usb:bus          (makes sure the USB directory exists)
                    └──> image:clean      (last: removes what earlier versions left in Docker)

update ──> station:update ───> station:renew ──┬──> config:init, image:build, usb:bus
           (gets the newest main)              └──> image:clean     (after starting; copies the records if .env says so)

phone:tailscale, phone:direct ──> config:init, station:up

demo ──> demo:up ───> image:build, image:clean
demo:try-model ─────> image:build

check ──┬──> code:check ──┬──> code:lint
        │                 └──> code:race
        └──> config:check

release:tag ───> release:check ───> check

ui:test, ui:shots ──> ui:install      (skipped if it is there)

usb:check ─────> image:build, usb:bus
image:check ───> image:build
install:check    (runs in containers of its own)
image:rx         (builds only the test of aetherrf-rx)
```

## The ones you will use

| Task | Does |
| --- | --- |
| `task up`, `task down`, `task status` | Run the station |
| `task update` | [Update the station](DEPLOYMENT.md#upgrade) to the newest `main`: get it, build it, start it, clean up |
| `task station:renew` | The same without getting anything: start the version that is in this folder |
| `task ui` | Print the link that opens the [web page](UI.md) |
| `task phone:tailscale`, `task phone:direct`, `task phone:link`, `task phone:off` | Use the station [from a phone](PHONE.md) |
| `task root:setup`, `task root:phone`, `task root:status`, `task root:reset` | Let what only owners may do [wait for your fingerprint](ROOT.md) |
| `task voice:on`, `task voice:off`, `task voice:status`, `task voice:logs` | [Talk with the station](VOICE.md). The page has the same under Settings, Voice |
| `task demo`, `task demo:down` | Try the app, with its web page, on simulated data |
| `task demo:try-model -- --model qwen3.5:9b` | [Try a model](MODEL_TRIAL.md) of yours with the station's questions, on simulated data |
| `task check` | Everything that must pass before a change is done |
| `task code:race` | All tests with the race detector. The scenarios and the tests of the radio run in parts at once, because one after the other they reach the 10 minutes that Go gives a package |
| `task ui:test` | The browser tests. Also run them after a change to the page or the API |
| `task ui:basemap` | Make the [map](MAP.md) of the page anew, from the internet. Only after a change to `tools/basemap` |
| `task code:test -- -run TestG ./tests/scenario` | Pass options through to `go test` |
| `task code:video` | Test the making of video with the `ffmpeg` of this computer. It is in no other task, because not every computer has one |
| `task docs:bands` | Update [the band table](BANDS.md), [the list of signals](SIGNALS.md), [the processing](PROCESSING.md) and [the methods](METHODS.md) after a change to `internal/bands`, `internal/finder`, `internal/processing`, `internal/library` or a limit it names |
| `task docs:samples` | Run the samples in [the documents](workflows/DEVELOP.md#documents-and-samples) |
| `task release:notes` | Print what is on `main` and in no version yet |
| `task release:protect` | Have GitHub [refuse to change a version](RELEASES.md#a-version-never-changes). Once |
| `task branch:list`, `task branch:clean` | See which [branches](RELEASES.md#branches) are merged, and delete those |
| `task release:version` | Print the version of this copy |
| `task gh:login`, `task gh:status`, `task gh:list` | Sign a [GitHub profile](workflows/GITHUB.md) in, see who it is, and see them all |
| `task gh:run -- pr list --state open` | Run any GitHub CLI command with the profile |
| `task gh:pr-create -- --base main --title "..." --body "..."` | Open a pull request with the profile |
| `task image:speed` | Measure how fast this computer reads television, without a radio and without stopping the station |
| `task image:rx` | Test the program that receives for listening and for reading messages, without a radio |
| `task install:check` | Check the install scripts, also the one for Windows |
| `task image:check` | Check that the image runs and holds no program that can transmit |
| `task image:clean` | Remove the images and build cache of earlier versions, [and nothing else](DEPLOYMENT.md#disk-space). `task up` does it too |
| `task usb:check` | Ask the HackRF who it is |
| `task access:enroll -- --name x --kind standalone --level read` | Create a [login](CLIENTS.md) |
| `task access:list`, `task access:revoke -- cli_…` | See the logins, and end one |
| `task station:backup` | [Copy the journal](DEPLOYMENT.md#data) to `backups/` |
| `task station:problems` | What [went wrong](LOGS.md) in the last 24 hours, and what to do |
| `task station:logs` | Follow the station's log |
| `task station:hold`, `task station:release` | Emergency stop, and its end |

To add a task, put it in the file for the thing it manages. If it manages something new,
add a file and include it in `Taskfile.yml`.
