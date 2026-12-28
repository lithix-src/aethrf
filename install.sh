#!/usr/bin/env bash
# Installs the station on this computer, or updates it. Run it again at any time: it keeps
# records and settings. On Windows start install.cmd instead. See docs/INSTALL.md.
set -euo pipefail

VOLUME=aetherrf_journal
IMAGE=aetherrf:local
CONFIG=config/station.yaml

here=$(cd "$(dirname "$0")" && pwd -P)
# wsl and root are used in install-docker.sh too.
yes='' update=1 wsl='' root='' container='' from='' version=dev stopped='' copy='' link='' said=''

say() { printf '%s\n' "$*"; }
step() { printf '\n== %s\n' "$*"; }
stop() {
  said=1
  printf '\nStopped: %s\n' "$1" >&2
  shift
  [ $# -eq 0 ] || printf '%s\n' "$@" >&2
  exit 1
}

# ask QUESTION DEFAULT [WITH_YES]: no answer at all is a no. --yes answers with WITH_YES, or yes.
ask() {
  local answer=
  if [ -n "$yes" ]; then
    [ "${3:-y}" = y ]
    return
  fi
  if [ "$2" = y ]; then printf '\n%s [Y/n] ' "$1"; else printf '\n%s [y/N] ' "$1"; fi
  read -r answer || { say; return 1; }
  case "${answer:-$2}" in [yY] | [yY][eE][sS]) return 0 ;; *) return 1 ;; esac
}

d() { if [ -n "$root" ]; then sudo docker "$@"; else docker "$@"; fi; }
dc() {
  if [ -n "$root" ]; then
    sudo env "AETHERRF_VERSION=$version" docker compose "$@"
  else
    AETHERRF_VERSION=$version docker compose "$@"
  fi
}

# If anything goes wrong while the records are copied, the station that was there goes on.
# shellcheck disable=SC2329 # The trap calls it.
finish() {
  local code=$?
  [ -z "$copy" ] || rm -rf "$copy"
  if [ -n "$stopped" ]; then
    say "The station that was there is started again."
    d start "$stopped" >/dev/null || say "It did not start. Try: docker start $stopped"
  fi
  if [ "$code" != 0 ] && [ -z "$said" ]; then say "It ended early. The last message above says why. You can run it again."; fi
  exit "$code"
}

# shellcheck source=deploy/install-docker.sh
. "$here/deploy/install-docker.sh"

computer() {
  [ "$(uname -s)" = Linux ] || stop "the station needs Linux, or Windows with WSL 2." \
    "Docker on macOS cannot reach the HackRF."
  case "$(uname -m)" in
  x86_64 | aarch64 | arm64) ;;
  *) stop "this system is not supported: $(uname -m). It has to be 64-bit, x86 or ARM." ;;
  esac
  if [ "$(id -u)" = 0 ] && [ -n "${SUDO_USER:-}" ]; then
    stop "start it without sudo. It asks for your password when it needs it."
  fi
  case "$(uname -r)" in *[mM]icrosoft*) wsl=1 ;; esac
}

newer_version() {
  local count
  [ -n "$update" ] && [ -e .git ] && command -v git >/dev/null || return 0
  [ "$(git branch --show-current 2>/dev/null)" = main ] || return 0
  if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
    say "You changed files of AetherRF in this folder, so it is not updated."
    return 0
  fi
  if ! GIT_TERMINAL_PROMPT=0 git fetch --quiet origin main; then
    say "Could not look for a newer version. This goes on with the one that is here."
    return 0
  fi
  count=$(git rev-list --count HEAD..FETCH_HEAD)
  [ "$count" != 0 ] || return 0
  say "There is a newer version, with $count changes. \"Upgrading\" in CHANGELOG.md and the notes in changes/"
  say "say what to look out for."
  ask "Get it?" y || return 0
  git merge --quiet --ff-only FETCH_HEAD || stop "this folder has changes of its own, so it cannot be updated."
  # The script itself may be another one now.
  exec bash "$here/install.sh" --no-update ${yes:+--yes}
}

# Settings that are in force and not in this folder must not be replaced by the examples: they
# say what is watched, and how long records are kept.
settings() {
  local file
  container=$(d ps -aq --filter label=com.docker.compose.project=aetherrf \
    --filter label=com.docker.compose.service=station --filter label=com.docker.compose.oneoff=False | head -n 1)
  [ -z "$container" ] || from=$(d inspect -f '{{index .Config.Labels "com.docker.compose.project.working_dir"}}' "$container")
  if [ -n "$from" ] && [ "$from" != "$here" ]; then
    if [ -e .env ] || [ -e "$CONFIG" ]; then
      stop "there already is a station, and it was started from another folder: $from" \
        "To go on with its settings, run the script there. To use the settings of this folder" \
        "instead, run \"docker compose down\" there first, and then this again. Its records stay."
    fi
  fi
  if [ ! -e .env ]; then take_over_env; fi
  file=.env
  [ ! -e .env.new ] || file=.env.new
  file=$(sed -n 's/^AETHERRF_CONFIG_FILE=//p' "$file" | tr -d '\r' | tail -n 1)
  file=${file:-deploy/aetherrf.example.yaml}
  if [ ! -e "$file" ]; then take_over_config "$file"; fi
}

take_over_env() {
  if [ -n "$from" ] && [ "$from" != "$here" ] && [ -e "$from/.env" ]; then
    say "Taking over .env from $from"
    cp "$from/.env" .env.new
    return
  fi
  if [ -n "$from" ] && [ "$from" != "$here" ] && [ ! -d "$from" ]; then
    stop "the folder of your station is gone: $from" \
      "Its settings in .env are missing. If you have a copy, put it into this folder. If not, begin with" \
      "the example, and run this again:" "  cp deploy/env.example .env"
  fi
  cp deploy/env.example .env.new
  if [ -n "$container" ] && [ "$(d inspect -f '{{.HostConfig.NetworkMode}}' "$container")" = none ]; then
    say "Your station has no web page yet, because its port is closed. It can be opened for this computer"
    say "only. Each request then needs a login."
    ask "Open it?" n n || sed 's/^COMPOSE_FILE=/# &/' deploy/env.example >.env.new
  fi
}

take_over_config() {
  mkdir -p "$(dirname "$1")"
  if [ -n "$container" ]; then
    say "Taking over the settings of your station."
    d cp "$container:/etc/aetherrf/aetherrf.yaml" "$1.new" >/dev/null ||
      stop "the settings of your station could not be read. Copy its $1 into this folder."
    if [ -n "$root" ]; then sudo chown "$(id -u):$(id -g)" "$1.new"; fi
  elif d volume inspect "$VOLUME" >/dev/null 2>&1; then
    stop "there are records of an earlier station, but not its settings." \
      "They say how long records are kept, so this does not guess. Copy $1 and .env from its" \
      "folder into this one. If they are gone, begin with the example, and run this again:" \
      "  mkdir -p $(dirname "$1") && cp deploy/aetherrf.example.yaml $1"
  else
    cp deploy/aetherrf.example.yaml "$1.new"
  fi
  settings_file=$1
}

# What was prepared above counts only once someone agreed.
keep_settings() {
  if [ -e .env.new ]; then mv .env.new .env; fi
  if [ -n "${settings_file:-}" ]; then mv "$settings_file.new" "$settings_file"; fi
}

plan() {
  step "What happens now"
  say "- The station is built from this folder: $here"
  say "  The first time this downloads several hundred MB and takes some minutes."
  if [ -n "$had" ]; then
    say "- Your station is replaced by the new one. Its records and settings stay, also who can reach it."
  else
    say "- It is started, and starts again whenever Docker does. It only receives."
    say "- Its web page can be opened on this computer only, with a login."
  fi
  ask "Go on?" y || { rm -f .env.new "${settings_file:-.env}.new"; stop "nothing was changed."; }
}

build() {
  step "Building the station"
  if [ -e .git ] && command -v git >/dev/null; then
    version=$(git describe --tags --match 'v*' --always --dirty 2>/dev/null) || version=dev
  fi
  dc build || stop "it could not be built.${had:+ The station that was there is as before.}" \
    "The reason is above. Without the internet it cannot be built. Then run this again."
}

copy_records() {
  local label='{{index .Config.Labels "org.opencontainers.image.version"}}' was=
  [ -n "$had" ] || return 0
  if [ -n "$container" ]; then was=$(d inspect -f "$label" "$container"); fi
  case "$version" in
  dev | *-dirty) ;;
  "$was") return 0 ;; # The same program cannot change how records are stored.
  esac
  say
  say "A newer version can change how records are stored, and an older one cannot read them then."
  if ! ask "Copy the records to backups/ first? Observing pauses for a moment." y; then return 0; fi
  copy=backups/$(date +%Y%m%d-%H%M%S)
  mkdir -p "$copy"
  chmod 700 "$copy"
  if [ -n "$container" ]; then
    stopped=$container
    dc stop station
  fi
  d run --rm --network none -v "$VOLUME:/from:ro" --entrypoint tar "$IMAGE" -C /from -cf - . | tar -C "$copy" -xf - ||
    stop "the records could not be copied. Is the disk full?" "Nothing else was changed."
  chmod 700 "$copy" # Again, because the copy brought the mode of the original.
  say "Copied to $here/$copy. It holds the logins too, so keep it private."
  copy=
}

start() {
  step "Starting the station"
  # The kernel makes this directory with the first USB device, and the container needs it.
  d run --rm --network none -v /dev:/host-dev --entrypoint mkdir "$IMAGE" -p /host-dev/bus/usb
  stopped=
  if ! dc up -d --no-build --wait; then
    dc logs --tail 20 station || true
    stop "the station did not start. The last lines above say why." "Nothing was deleted."
  fi
  if [ -f tools/image-clean/clean.sh ]; then
    DOCKER="${root:+sudo }docker" sh tools/image-clean/clean.sh || true
  fi
}

# value NAME: a text of the receiver in the status that the station printed.
value() {
  printf '%s\n' "$status" | sed -n '/"receiver": {/,/^  }/p' |
    sed -n 's/^    "'"$1"'": "\(.*\)",\{0,1\}$/\1/p' |
    sed 's/\\"/"/g; s/\\u0026/\&/g; s/\\u003c/</g; s/\\u003e/>/g; s/\\\\/\\/g'
}

radio() {
  # After an update the next scan can be minutes away, so that is not waited for.
  local status state=unknown i tries=12
  [ -z "$had" ] || tries=3
  step "Looking for the HackRF"
  for ((i = 1; i <= tries; i++)); do
    status=$(dc exec -T station aetherrf status) || status=
    state=$(value state)
    case "$state" in ok | error | unavailable) break ;; esac
    [ "$i" = "$tries" ] || sleep 5
  done
  case "$state" in
  ok) say "The HackRF works: the first scan is done." ;;
  error | unavailable)
    say "The station runs, but it cannot use the HackRF yet:"
    say "  $(value detail)"
    say "It keeps trying, so nothing has to be started again. More help: docs/workflows/OPERATE.md"
    ;;
  *) say "The station runs. Its first scan is not done yet. The page will show it." ;;
  esac
}

sign_in() {
  local text
  step "Your station"
  if [ -n "$had" ] && ! ask "Make a new link that signs you in? Not needed if your browser still knows you." n n; then
    say "Open http://127.0.0.1:8437 if its port is open. For a new link later, run in this folder:"
    say "  ${root:+sudo }docker compose exec station aetherrf sign-in"
    return
  fi
  if ! text=$(dc exec -T station aetherrf sign-in 2>&1); then
    say "$text"
    say "To open the page, remove the # in front of COMPOSE_FILE in .env, and run this again."
    return
  fi
  say "$text"
  link=$(printf '%s\n' "$text" | sed -n 's/^ *\(http[^ ]*\)$/\1/p' | head -n 1)
  open_page
}

open_page() {
  if [ -n "$wsl" ] && command -v powershell.exe >/dev/null; then
    if ask "Open it in your browser now?" y; then powershell.exe -NoProfile -Command "Start-Process '$link'" || true; fi
  elif [ -n "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ] && command -v xdg-open >/dev/null; then
    if ask "Open it in your browser now?" y; then xdg-open "$link" >/dev/null 2>&1 || true; fi
  else
    say "To open it from another computer, run this there, keep it open, and use the link there:"
    say "  ssh -L 8437:127.0.0.1:8437 $(id -un)@$(uname -n)"
  fi
}

usage() {
  say "Installs the AetherRF station on this computer, or updates it."
  say
  say "  ./install.sh             asks before it changes anything"
  say "  ./install.sh --yes       agrees to everything that is needed, for scripts. It adds nobody to the"
  say "                           group docker, opens no closed port, and makes a link only the first time"
  say "  ./install.sh --no-update does not look for a newer version"
}

main() {
  while [ $# -gt 0 ]; do
    case "$1" in
    --yes) yes=1 ;;
    --no-update) update= ;;
    -h | --help) usage && exit 0 ;;
    *) usage >&2 && exit 2 ;;
    esac
    shift
  done
  cd "$here"
  trap finish EXIT
  trap 'exit 130' INT TERM HUP
  computer
  docker_program
  docker_answers
  docker_suits
  newer_version
  had=
  if d volume inspect "$VOLUME" >/dev/null 2>&1; then had=1; fi
  rm -f .env.new
  settings
  plan
  keep_settings
  build
  copy_records
  start
  radio
  sign_in
}

# Read as a whole before it runs, because an update replaces this file.
main "$@"
exit
