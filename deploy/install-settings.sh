# The part of install.sh that looks after .env and the settings file. It never replaces either.
# shellcheck shell=bash disable=SC2154 # install.sh sets what is not here.

CONFIG=config/station.yaml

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
  settings_file=$file
  if [ ! -e "$file" ]; then take_over_config "$file"; fi
  if [ -n "$name" ] && [ -z "$fresh" ]; then
    rm -f .env.new "$file.new"
    stop "your station has a name already, and its records carry it. Nothing was changed." \
      "To give later records another one, change station_id in $file and run this without --name."
  fi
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
    if [ -n "$name" ]; then sed -i "s/^station_id: [^ ]*/station_id: $name/" "$1.new"; fi
    fresh=1
  fi
}

# What was prepared above counts only once someone agreed.
keep_settings() {
  if [ -e .env.new ]; then mv .env.new .env; fi
  if [ -e "$settings_file.new" ]; then mv "$settings_file.new" "$settings_file"; fi
}

# Lets the new program read the settings, before anything is built with them or replaced.
check_settings() {
  local said
  if ! said=$(d run --rm -i --network none --entrypoint /out/aetherrf "$PROGRAM" \
    check-config --config /dev/stdin 2>&1 <"$settings_file"); then
    printf '\n%s\n' "$said" | sed "s|^aetherrf: /dev/stdin: invalid config:|There is a mistake in $settings_file:|; s|/dev/stdin|$settings_file|" >&2
    stop "correct $settings_file and run this again.${had:+ Your station runs as before.}" \
      "docs/CONFIGURATION.md explains every setting."
  fi
}

# The variables of .env count only now, together with the file.
check_environment() {
  local said
  if ! said=$(dc run --rm --no-deps -T station check-config 2>&1); then
    printf '\n%s\n' "$said" >&2
    stop "correct .env and run this again.${had:+ Your station runs as before.}" \
      "docs/CONFIGURATION.md explains every setting."
  fi
}
