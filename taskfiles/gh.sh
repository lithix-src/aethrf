#!/bin/sh
# Runs the GitHub CLI with the login of one profile, for `task gh:…`. Each profile is a folder
# of its own, so agents with different accounts never change each other's login.
# See docs/workflows/GITHUB.md.
set -eu

default=aethrf
profile=${GH_PROFILE:-$default}
profiles=${GH_PROFILES_DIR:-$HOME/.config/gh-profiles}

fail() { echo "gh: $*" >&2; exit 1; }

# The same as ^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$, which grep would check line by line.
valid() (
  LC_ALL=C
  case $1 in ''|[!A-Za-z0-9]*|*[!A-Za-z0-9._-]*) exit 1 ;; esac
  [ "${#1}" -le 64 ]
)

valid "$profile" || fail "GH_PROFILE has to be 1 to 64 letters, digits, dots, underscores or hyphens, and start with a letter or digit."
case $profiles in /*) ;; *) fail "GH_PROFILES_DIR has to be an absolute path." ;; esac

dir=$profiles/$profile
login="task gh:login"
[ "$profile" = "$default" ] || login="$login GH_PROFILE=$profile"

# A token in the environment would win over the profile, so it is left out.
scoped() {
  env -u GH_TOKEN -u GITHUB_TOKEN -u GH_ENTERPRISE_TOKEN -u GITHUB_ENTERPRISE_TOKEN GH_CONFIG_DIR="$dir" gh "$@"
}

installed() { command -v gh >/dev/null || fail "the GitHub CLI is not installed. Get it from https://cli.github.com."; }

# Before 2.75, gh read the token of the last login of any profile from the keyring. A token
# that is in the profile's own file is not affected.
own_token() {
  if grep -q oauth_token "$dir/hosts.yml" 2>/dev/null; then return; fi
  version=$(scoped --version | sed -n 's/^gh version \([0-9]*\)\.\([0-9]*\)\..*/\1 \2/p')
  major=${version% *} minor=${version#* }
  if [ "${major:-0}" -gt 2 ] || { [ "${major:-0}" -eq 2 ] && [ "$minor" -ge 75 ]; }; then return; fi
  fail "this version mixes up the logins of profiles in the keyring. Update the GitHub CLI to 2.75 or newer."
}

ready() {
  installed
  [ -s "$dir/hosts.yml" ] || fail "profile $profile is not signed in. Run: $login"
  own_token
}

has_head() {
  for arg; do
    case $arg in --head|--head=*|-H*) return 0 ;; esac
  done
  return 1
}

action=${1:-}
[ $# -eq 0 ] || shift

case $action in
  login)
    installed
    mkdir -p -m 700 "$dir"
    scoped auth login --hostname github.com --git-protocol ssh "$@"
    ;;
  status)
    installed
    echo "Profile: $profile"
    echo "GH_CONFIG_DIR: $dir"
    if [ -s "$dir/hosts.yml" ]; then own_token; fi
    scoped auth status || fail "to sign profile $profile in, run: $login (never gh auth login by itself)"
    ;;
  list)
    echo "Profiles in $profiles:"
    { echo "$default"; echo "$profile"; ls "$profiles" 2>/dev/null || true; } | sort -u | while IFS= read -r name; do
      valid "$name" || continue
      [ -d "$profiles/$name" ] || [ "$name" = "$default" ] || [ "$name" = "$profile" ] || continue
      marks=
      [ "$name" != "$default" ] || marks=default
      [ "$name" != "$profile" ] || marks="${marks:+$marks, }in use"
      state="not signed in"
      [ ! -s "$profiles/$name/hosts.yml" ] || state="has a login"
      echo "  $name${marks:+ ($marks)}: $state"
    done
    ;;
  run)
    [ $# -gt 0 ] || fail 'give the command after "--", such as: task gh:run -- pr list --state open'
    ready
    scoped "$@"
    ;;
  pr-create)
    [ $# -gt 0 ] || fail 'give the options after "--", such as: task gh:pr-create -- --base main --title "..." --body "..."'
    if [ "$(git branch --show-current)" = main ] && ! has_head "$@"; then
      fail "this is main. Switch to the branch of the change, or name it with --head."
    fi
    ready
    scoped pr create "$@"
    ;;
  *) fail "use login, status, list, run or pr-create" ;;
esac
