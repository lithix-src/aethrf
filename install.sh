#!/usr/bin/env bash
# Installs the station on this computer, or updates it. Run it again at any time: it keeps
# records and settings. Alone, without the other files of AetherRF, it gets them first. On Windows start
# install.cmd instead. See docs/INSTALL.md.
set -euo pipefail

VOLUME=aetherrf_journal
IMAGE=aetherrf:local
PROGRAM=aetherrf:check # Only until the settings are checked.
HOME_PAGE=https://github.com/lithix-src/aethrf

here=$(cd "$(dirname "$0")" && pwd -P)
# The files in deploy/ use these too.
# shellcheck disable=SC2034
yes='' update=1 look='' name='' fresh='' wsl='' root='' had='' checking='' container='' from='' version=dev stopped='' copy='' link='' said=''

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
  [ -z "$checking" ] || d image rm "$PROGRAM" >/dev/null 2>&1 || true
  if [ -n "$stopped" ]; then
    say "The station that was there is started again."
    d start "$stopped" >/dev/null || say "It did not start. Try: docker start $stopped"
  fi
  if [ "$code" != 0 ] && [ -z "$said" ]; then say "It ended early. The last message above says why. You can run it again."; fi
  exit "$code"
}

# get_files gets AetherRF into a folder of its own and goes on there. It may replace nothing.
get_files() {
  local folder=${HOME:?}/aetherrf new
  new=$folder.new
  if [ -e "$folder/deploy/install-docker.sh" ]; then
    say "Going on in $folder"
    exec bash "$folder/install.sh" "$@"
  fi
  [ -z "$look" ] || stop "this is only the install script. AetherRF itself is not on this computer yet, so there is nothing to check."
  [ ! -e "$folder" ] || stop "$folder is something else, and is left as it is." \
    "Get AetherRF into another folder and run install.sh there: $HOME_PAGE"
  say "This gets AetherRF from $HOME_PAGE"
  ask "Put it into $folder?" y || stop "nothing was changed."
  rm -rf "$new"
  if command -v git >/dev/null; then
    git clone --quiet "$HOME_PAGE" "$new" || { rm -rf "$new"; stop "it could not be downloaded. The reason is above."; }
  else
    mkdir "$new"
    if ! curl -fsSL "$HOME_PAGE/archive/refs/heads/main.tar.gz" | tar -xzf - -C "$new" --strip-components 1; then
      rm -rf "$new"
      stop "it could not be downloaded. It needs the internet, and git or curl."
    fi
    say "Without git it cannot get newer versions by itself. Install git first if you want that."
  fi
  mv "$new" "$folder"
  exec bash "$folder/install.sh" "$@"
}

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
  exec bash "$here/install.sh" --no-update ${yes:+--yes} ${name:+--name "$name"}
}

plan() {
  step "What happens now"
  say "- The station is built from this folder: $here"
  say "  The first time this downloads several hundred MB and takes some minutes."
  if [ -n "$had" ]; then
    say "- Your station is replaced by the new one. Its records and settings stay, also who can reach it."
  else
    say "- It is started, and starts again whenever Docker does. It only receives."
    say "- What it watches is in $settings_file, which you can change later."
    say "- Its web page can be opened on this computer only, with a login."
  fi
  ask "Go on?" y || { rm -f .env.new "$settings_file.new"; stop "nothing was changed."; }
}

build() {
  step "Building the station"
  if [ -e .git ] && command -v git >/dev/null; then
    version=$(git describe --tags --match 'v*' --always --dirty 2>/dev/null) || version=dev
  fi
  # The program alone comes first. It reads the settings, and the whole build uses it again.
  if d build --target build --build-arg "VERSION=$version" --tag "$PROGRAM" .; then
    checking=1
    check_settings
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
  if [ "$(sed -n 's/^AETHERRF_COPY_RECORDS=//p' .env | tr -d '\r' | tail -n 1)" != true ]; then
    say
    say "The records stay in place and are not copied. If this version stores them in another way, there is no way"
    say "back to the one before. To get a copy with each update, put AETHERRF_COPY_RECORDS=true into .env."
    return 0
  fi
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

# The kernel makes this directory with the first USB device, and the container needs it.
usb_bus() {
  d run --rm --network none -v /dev:/host-dev --entrypoint mkdir "$IMAGE" -p /host-dev/bus/usb
}

start() {
  step "Starting the station"
  stopped=
  if ! dc up -d --no-build --wait; then
    dc logs --tail 20 station || true
    stop "the station did not start. The last lines above say why." "Nothing was deleted."
  fi
  DOCKER="${root:+sudo }docker" sh tools/image-clean/clean.sh || true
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
  say "  ./install.sh --check     only looks whether everything is ready, and changes nothing"
  say "  ./install.sh --name garden"
  say "                           the name of a new station, which its records carry"
}

main() {
  local given=("$@")
  while [ $# -gt 0 ]; do
    case "$1" in
    --yes) yes=1 ;;
    --no-update) update= ;;
    --check) look=1 ;;
    --name)
      name=${2:-}
      [[ $name =~ ^[a-z][a-z0-9_-]{0,62}$ ]] ||
        stop "a name has lowercase letters, numbers, - and _, and starts with a letter. For example: --name garden"
      shift
      ;;
    -h | --help) usage && exit 0 ;;
    *) usage >&2 && exit 2 ;;
    esac
    shift
  done
  if [ ! -e "$here/deploy/install-docker.sh" ]; then get_files ${given[@]+"${given[@]}"}; fi
  # shellcheck source=deploy/install-docker.sh
  . "$here/deploy/install-docker.sh"
  # shellcheck source=deploy/install-settings.sh
  . "$here/deploy/install-settings.sh"
  # shellcheck source=deploy/install-look.sh
  . "$here/deploy/install-look.sh"
  cd "$here"
  if [ -n "$look" ]; then look_only; fi
  trap finish EXIT
  trap 'exit 130' INT TERM HUP
  computer
  docker_program
  docker_answers
  docker_suits
  newer_version
  if d volume inspect "$VOLUME" >/dev/null 2>&1; then had=1; fi
  rm -f .env.new
  settings
  ready
  plan
  keep_settings
  build
  usb_bus
  check_environment
  copy_records
  start
  radio
  sign_in
}

# Read as a whole before it runs, because an update replaces this file.
main "$@"
exit
