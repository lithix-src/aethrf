#!/bin/sh
# Turns the ways to the station from the owner's other devices on and off: it changes .env,
# and calls Tailscale. `task phone:…` runs it, and starts the station again. See docs/PHONE.md.
set -eu

ENV=.env
PORT=8437

say() { printf '%s\n' "$*"; }
stop() { say "$*" >&2; exit 1; }
wsl() { grep -qi microsoft "${AETHERRF_PROC_VERSION:-/proc/version}" 2>/dev/null; }

# The settings in .env. Lines with a # stay as they are.
get() { sed -n "s/^$1=//p" "$ENV" | tail -n 1; }
put() { # An empty value removes the setting.
  KEY=$1 VALUE=$2 awk 'BEGIN { k = ENVIRON["KEY"] "="; v = ENVIRON["VALUE"] }
    index($0, k) == 1 { if (v != "" && !done) print k v; done = 1; next } { print }
    END { if (v != "" && !done) print k v }' "$ENV" >"$ENV.new"
  cat "$ENV.new" >"$ENV"
  rm "$ENV.new"
}
# without LIST SEPARATOR ITEM, and with LIST SEPARATOR ITEM.
without() { say "$1" | tr "$2" '\n' | grep -vxF -- "$3" | paste -s -d "$2" - || true; }
with() { rest=$(without "$1" "$2" "$3"); say "${rest:+$rest$2}$3"; }
compose_with() { all=$(get COMPOSE_FILE); put COMPOSE_FILE "$(with "${all:-compose.yaml}" : "$1")"; }

# Tailscale runs in Linux, or on Windows and is called from WSL.
find_tailscale() {
  search_tailscale || stop "Tailscale does not answer. Install it on this computer from https://tailscale.com/download, sign in, and run this again."
}
search_tailscale() {
  for ts in tailscale tailscale.exe "/mnt/c/Program Files/Tailscale/tailscale.exe"; do
    if command -v "$ts" >/dev/null 2>&1 && "$ts" status >/dev/null 2>&1; then return 0; fi
  done
  return 1
}
# The address whose first page is the station, out of what "serve status" says.
served() { "$ts" serve status 2>/dev/null | tr -d '\r' | awk -v to="http://127.0.0.1:$PORT" '/^https:/ { at = $1; all = $0 } $2 == "/" && $NF == to { print at; if (all ~ /Funnel on/) print "funnel" }'; }
taken() { "$ts" serve status 2>/dev/null | tr -d '\r' | awk -v want="$1" '/^https:/ { at = $1; sub(/^https:\/\/[^:]*:?/, "", at); if (at == "") at = 443 } $1 == "|--" && at == want { print; exit }'; }

tailscale_on() {
  port=${1:-443}
  case $port in *[!0-9]*) stop "Usage: task phone:tailscale, or with another port of Tailscale: task phone:tailscale -- 8443" ;; esac
  find_tailscale
  if [ -z "$(served)" ]; then
    [ -z "$(taken "$port")" ] || stop "Tailscale already serves something else at port $port. Choose another one, for example: task phone:tailscale -- 10443"
    say "Asking Tailscale to pass your own devices on to the station. If it prints a link, open it to allow HTTPS."
    "$ts" serve --bg "--https=$port" "$PORT" || stop "Tailscale refused. On Linux it may need: sudo tailscale set --operator=\$USER"
  fi
  at=$(served)
  case $at in
    '') stop "Tailscale does not name an address for the station. See: tailscale serve status" ;;
    *funnel*) stop "Tailscale Funnel is on for this address, so the whole internet reaches it. Turn that off first: tailscale funnel reset" ;;
  esac
  at=$(say "$at" | head -n 1)
  compose_with compose.network.yaml
  put AETHERRF_ADDRESSES "$(with "$(get AETHERRF_ADDRESSES)" , "$at")"
  say "The station is at $at for the devices in your Tailscale network."
}

tailscale_off() {
  if ! search_tailscale; then
    [ -z "$(get AETHERRF_ADDRESSES)" ] || stop "Tailscale does not answer, so it could not be told to stop. Start it and run this again."
    return 0
  fi
  at=$(served | head -n 1)
  if [ -n "$at" ]; then
    port=${at#https://}
    case $port in *:*) port=${port##*:} ;; *) port=443 ;; esac
    "$ts" serve "--https=$port" off || stop "Tailscale refused. See: tailscale serve status"
    put AETHERRF_ADDRESSES "$(without "$(get AETHERRF_ADDRESSES)" , "$at")"
  fi
  say "Tailscale no longer leads to the station."
}

# The address of this computer in the home network. In WSL only Windows knows it.
own_address() {
  if wsl; then
    powershell.exe -NoProfile -Command '(Get-NetIPConfiguration | Where-Object { $_.IPv4DefaultGateway -and $_.NetAdapter.Status -eq "Up" }).IPv4Address.IPAddress' 2>/dev/null
  else
    ip -4 route get 192.0.2.1 2>/dev/null | sed -n 's/.* src \([0-9.]*\).*/\1/p'
  fi | tr -d '\r' | grep -E '^(10|192\.168|172\.(1[6-9]|2[0-9]|3[01]))\.' | head -n 1 || true
}

direct_on() {
  names=$(say "$*" | tr ' ' ',')
  names=${names:-$(own_address)}
  [ -n "$names" ] || stop "This computer's address was not found. Name it: task phone:direct -- 192.168.1.20"
  put AETHERRF_DIRECT_NAMES "$names"
  compose_with compose.phone.yaml
  say "The station opens port 8443 for $names, always encrypted."
}

direct_off() {
  put COMPOSE_FILE "$(without "$(get COMPOSE_FILE)" : compose.phone.yaml)"
  put AETHERRF_DIRECT_NAMES ""
  say "Port 8443 is closed. If you made a firewall rule for it, delete it too."
}

firewall() {
  say "" "If the phone gets no answer, your firewall is in the way."
  if wsl; then
    say "In a PowerShell window that was opened as administrator:" "" \
      "  New-NetFirewallRule -DisplayName AetherRF -Direction Inbound -Protocol TCP -LocalPort 8443 -Action Allow -Profile Private -RemoteAddress LocalSubnet" "" \
      "For a VPN of your router, add the range that it gives out: -RemoteAddress LocalSubnet,10.8.0.0/24"
  else
    say "Docker opens its ports in the firewall of Linux by itself. Another firewall has to let TCP port 8443 in from your network."
  fi
}

[ -f "$ENV" ] || stop "There is no .env yet. Run: task config:init"
what=${1:-}
[ $# -eq 0 ] || shift
case $what in
  tailscale) tailscale_on "$@" ;;
  tailscale-off) tailscale_off ;;
  direct) direct_on "$@" ;;
  direct-off) direct_off ;;
  firewall) firewall ;;
  first-direct) say "https://$(get AETHERRF_DIRECT_NAMES | cut -d , -f 1):8443" ;;
  *) stop "Usage: phone.sh tailscale | tailscale-off | direct | direct-off | firewall | first-direct" ;;
esac
