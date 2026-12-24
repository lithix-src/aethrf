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

## How it is organized

`Taskfile.yml` holds the shortcuts. Each file in `taskfiles/` manages one thing and works
by itself.

| Group | Manages | Needs |
| --- | --- | --- |
| `code:` | Format, lint, test and compile the Go code | Go 1.27, `golangci-lint` for lint |
| `config:` | Create and check the station's settings | Go for `config:check` |
| `image:` | Build and check the container image | Docker |
| `station:` | Start, stop, watch and back up the station | Docker |
| `usb:` | Connect the HackRF, and check the connection | Docker for `check`, usbipd for the rest |

Tasks name what they depend on, and Task runs independent ones at the same time:

```
up ──> station:up ──┬──> config:init      (skipped if the files exist)
                    └──> image:build      (Docker reuses unchanged layers)

check ──┬──> code:check ──┬──> code:lint
        │                 └──> code:race
        └──> config:check

usb:check ─────> image:build
image:check ───> image:build
```

## The ones you will use

| Task | Does |
| --- | --- |
| `task up`, `task down`, `task status` | Run the station |
| `task check` | Everything that must pass before a change is done |
| `task code:test -- -run TestG ./tests/scenario` | Pass options through to `go test` |
| `task usb:check` | Ask the HackRF who it is |

To add a task, put it in the file for the thing it manages. If it manages something new,
add a file and include it in `Taskfile.yml`.
