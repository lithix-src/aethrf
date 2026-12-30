# Reads and changes .env, for the scripts beside it. They read this file with ". env.sh".
# shellcheck shell=sh
ENV=.env

say() { printf '%s\n' "$*"; }
stop() { say "$*" >&2; exit 1; }
[ -f "$ENV" ] || stop "There is no .env yet. Run: task config:init"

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
# Files that Compose reads in addition.
compose_with() { all=$(get COMPOSE_FILE); put COMPOSE_FILE "$(with "${all:-compose.yaml}" : "$1")"; }
compose_without() { put COMPOSE_FILE "$(without "$(get COMPOSE_FILE)" : "$1")"; }
