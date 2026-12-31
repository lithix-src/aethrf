# The part of install.sh that finds out whether everything is ready. It changes nothing.
# shellcheck shell=bash disable=SC2034,SC2154 # install.sh sets and reads what is not here.

PORT=8437
SPACE_GB=6 # What a first build takes, measured on 2026-12-30, and some room.

# A program on this computer answers at once. In WSL a port that nobody uses may stay silent for two minutes
# instead of refusing, so this waits no longer than it has to.
port_used() { timeout 2 bash -c 'exec 3<>"/dev/tcp/127.0.0.1/$1"' - "$PORT" 2>/dev/null; }

# The station of this computer uses the port itself, and a closed one is not needed.
port_wanted() {
  local file=.env
  [ ! -e .env.new ] || file=.env.new
  [ -e "$file" ] || file=deploy/env.example
  [ -z "$container" ] && grep -q '^COMPOSE_FILE=.*compose\.network\.yaml' "$file"
}

# free_gb: the space where Docker keeps its files, or nothing if that is not on this file system.
free_gb() {
  local folder
  folder=$(d info --format '{{.DockerRootDir}}' 2>/dev/null) || return 0
  [ -d "$folder" ] || return 0
  df -Pk "$folder" 2>/dev/null | awk 'NR == 2 { print int($4 / 1048576) }'
}

# What would stop a new station only after it was built.
ready() {
  local free
  if port_wanted && port_used; then
    rm -f .env.new "$settings_file.new"
    stop "another program uses port $PORT, which the page of the station needs. Nothing was changed." \
      "End that program, and run this again. To see which one it is: sudo ss -ltnp 'sport = :$PORT'"
  fi
  free=$(free_gb)
  if [ -z "$had" ] && [ -n "$free" ] && [ "$free" -lt "$SPACE_GB" ]; then
    say
    say "Docker has only $free GB left on its disk. The first build needs about $SPACE_GB."
  fi
}

good() { printf '  ok  %s\n' "$*"; }
bad() {
  printf '  !!  %s\n' "$*"
  problems=$((problems + 1))
}
note() { printf '  --  %s\n' "$*"; }

usb_radios() {
  local id found='' at
  for at in /sys/bus/usb/devices/*/idVendor; do
    [ -e "$at" ] || continue
    id=$(cat "$at" 2>/dev/null):$(cat "${at%Vendor}Product" 2>/dev/null)
    case "$id" in
    1d50:6089) found="$found, a HackRF One" ;;
    0bda:2832 | 0bda:2838) found="$found, an RTL-SDR" ;;
    esac
  done
  printf '%s' "${found#, }"
}

look_docker() {
  if ! command -v docker >/dev/null || ! docker compose version >/dev/null 2>&1; then
    bad "Docker with Compose is missing. ./install.sh helps to install it."
    return 1
  fi
  if docker info >/dev/null 2>&1; then
    good "Docker answers."
  elif docker info 2>&1 | grep -q 'ermission denied'; then
    note "Docker may only be used by root here. ./install.sh asks for your password, and this cannot look further."
    return 1
  else
    bad "Docker is installed and does not answer. Start it${wsl:+, for example Rancher Desktop}."
    return 1
  fi
}

look_station() {
  local free said status file
  container=$(d ps -aq --filter label=com.docker.compose.project=aetherrf \
    --filter label=com.docker.compose.service=station --filter label=com.docker.compose.oneoff=False | head -n 1)
  free=$(free_gb)
  if [ -z "$free" ]; then
    note "Space: Docker keeps its files where this cannot look."
  elif [ -z "$container" ] && [ "$free" -lt "$SPACE_GB" ]; then
    bad "Space: $free GB are free for Docker. The first build needs about $SPACE_GB."
  else
    good "Space: $free GB are free for Docker."
  fi
  if ! port_wanted; then
    good "Port $PORT belongs to your station, or is closed."
  elif port_used; then
    bad "Port $PORT is used by another program."
  else
    good "Port $PORT is free."
  fi
  if [ -z "$container" ]; then
    note "There is no station on this computer yet."
    return
  fi
  file=$(sed -n 's/^AETHERRF_CONFIG_FILE=//p' .env 2>/dev/null | tr -d '\r' | tail -n 1)
  file=${file:-deploy/aetherrf.example.yaml}
  if ! status=$(d exec "$container" aetherrf status 2>&1); then
    bad "The station does not answer. Its last lines: ${root:+sudo }docker logs --tail 20 $container"
    return
  fi
  good "The station runs."
  case "$(value state)" in
  ok) good "It uses its radio." ;;
  error | unavailable) bad "It cannot use its radio: $(value detail)" ;;
  *) note "It has not used its radio yet." ;;
  esac
  [ -e "$file" ] || return 0
  if said=$(d exec -i "$container" aetherrf check-config --config /dev/stdin 2>&1 <"$file"); then
    good "Settings: $file has no mistake."
  else
    bad "Settings: $file has a mistake."
    printf '%s\n' "$said" | sed 1d
  fi
}

look_only() {
  local problems=0 radios
  step "Looking, without changing anything"
  computer
  good "Computer: $(uname -s) on $(uname -m)${wsl:+, in WSL}"
  if look_docker; then look_station; fi
  radios=$(usb_radios)
  if [ -n "$radios" ]; then
    good "USB: $radios is plugged in."
  elif [ -n "$wsl" ]; then
    note "USB: WSL has no radio. Start install.cmd in Windows, which hands it over."
  else
    note "USB: no radio is plugged in. The station also starts without one."
  fi
  say
  if [ "$problems" = 0 ]; then
    say "Nothing stands in the way. Nothing was changed."
    exit 0
  fi
  say "$problems to look at, marked with !!. Nothing was changed."
  exit 1
}
