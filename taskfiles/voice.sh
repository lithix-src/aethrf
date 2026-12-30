#!/bin/sh
# Turns speech on and off: it changes .env. `task voice:on` and `task voice:off` run it, and
# start the station again. See docs/VOICE.md.
set -eu
. "$(dirname "$0")/env.sh"

case ${1:-} in
  on)
    compose_with compose.voice.yaml
    say "Speech is on from the next start. The first time, about 500 MB are downloaded, and it takes some minutes."
    ;;
  off)
    compose_without compose.voice.yaml
    say "Speech is off. Its image stays on the disk until you remove it: docker image rm aetherrf-speech:local"
    ;;
  *) stop "Usage: voice.sh on | off" ;;
esac
