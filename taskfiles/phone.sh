#!/bin/sh
# Turns the ways to the station from the owner's other devices on and off: it changes .env,
# and calls Tailscale. `task phone:…` runs it, and starts the station again. See docs/PHONE.md.
set -eu

PORT=8437
LINKS=8438 # Only the page for links, which may face the internet. Never PORT.

wsl() { grep -qi microsoft "${AETHERRF_PROC_VERSION:-/proc/version}" 2>/dev/null; }

. "$(dirname "$0")/env.sh"

# Tailscale runs in Linux, or on Windows and is called from WSL. The tests name another place for the
# one of Windows, or they would change the real one of whoever runs them.
windows_tailscale=${AETHERRF_WINDOWS_TAILSCALE:-/mnt/c/Program Files/Tailscale/tailscale.exe}
find_tailscale() {
  search_tailscale || stop "Tailscale does not answer. Install it on this computer from https://tailscale.com/download, sign in, and run this again."
}
search_tailscale() {
  for ts in tailscale tailscale.exe "$windows_tailscale"; do
    if command -v "$ts" >/dev/null 2>&1 && "$ts" status >/dev/null 2>&1; then return 0; fi
  done
  return 1
}
# The address whose first page is the station, out of what "serve status" says.
served() { "$ts" serve status 2>/dev/null | tr -d '\r' | awk -v to="http://127.0.0.1:${1:-$PORT}" '/^https:/ { at = $1; all = $0 } $2 == "/" && $NF == to { print at; if (all ~ /Funnel on/) print "funnel" }'; }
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

# Funnel leads from the internet to the page for links, on one of the two ports that it may use beside 443.
links_on() {
  find_tailscale
  if [ -z "$(served "$LINKS")" ]; then
    port=
    for one in 8443 10000; do
      case $one:$(get COMPOSE_FILE) in 8443:*compose.phone.yaml*) continue ;; esac
      if [ -z "$(taken "$one")" ]; then port=$one; break; fi
    done
    [ -n "$port" ] || stop "Tailscale already serves something else at ports 8443 and 10000. Free one of them: tailscale serve status"
    say "Asking Tailscale to lead from the internet to the page for links, and to nothing else. If it prints a link, open it to allow that."
    "$ts" funnel --bg "--https=$port" "$LINKS" || stop "Tailscale refused. On Linux it may need: sudo tailscale set --operator=\$USER"
  fi
  at=$(served "$LINKS")
  case $at in
    *funnel*) ;;
    *) stop "Tailscale does not lead there from the internet. See: tailscale funnel status" ;;
  esac
  at=$(say "$at" | head -n 1)
  compose_with compose.network.yaml
  compose_with compose.guest.yaml
  put AETHERRF_GUEST_ADDRESS "$at"
  say "Links lead to $at/share. The station answers there only while a link is in use. The rest of it stays as closed as it was."
}

links_off() {
  at=$(get AETHERRF_GUEST_ADDRESS)
  if search_tailscale; then
    at=$(served "$LINKS" | head -n 1)
    [ -z "$at" ] || "$ts" funnel "--https=${at##*:}" off || stop "Tailscale refused. See: tailscale funnel status"
  elif [ -n "$at" ]; then
    stop "Tailscale does not answer, so it could not be told to stop. Start it and run this again."
  fi
  compose_without compose.guest.yaml
  put AETHERRF_GUEST_ADDRESS ""
  say "No link leads to the station any more."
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
  compose_without compose.phone.yaml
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

what=${1:-}
[ $# -eq 0 ] || shift
case $what in
  tailscale) tailscale_on "$@" ;;
  tailscale-off) tailscale_off ;;
  links) links_on ;;
  links-off) links_off ;;
  direct) direct_on "$@" ;;
  direct-off) direct_off ;;
  firewall) firewall ;;
  first-direct) say "https://$(get AETHERRF_DIRECT_NAMES | cut -d , -f 1):8443" ;;
  *) stop "Usage: phone.sh tailscale | tailscale-off | links | links-off | direct | direct-off | firewall | first-direct" ;;
esac
