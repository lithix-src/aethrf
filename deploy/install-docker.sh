# The part of install.sh that finds Docker, or helps to get it. It changes nothing without asking.
# shellcheck shell=bash disable=SC2034 # install.sh reads "root".

GUIDE=https://docs.docker.com/engine/install/

# The first of the packages that this system offers. The old docker-compose 1 does not count.
offered() {
  local name candidate
  for name in "$@"; do
    candidate=$(apt-cache policy "$name" 2>/dev/null | sed -n 's/^ *Candidate: //p')
    case "$name:$candidate" in *: | *:"(none)" | docker-compose:1.*) ;; *) printf '%s' "$name" && return ;; esac
  done
}

# install_packages WHY PACKAGE...
install_packages() {
  local why=$1
  shift
  say "$why This would install it from your system's own packages:"
  say "  sudo apt-get install -y $*"
  ask "Install it?" n || stop "nothing was installed." "You can install Docker yourself: $GUIDE"
  sudo apt-get update
  sudo apt-get install -y "$@"
  hash -r
}

docker_program() {
  local engine compose buildx
  command -v docker >/dev/null && docker compose version >/dev/null 2>&1 && return
  if [ -n "$wsl" ]; then no_engine_in_wsl; fi
  command -v apt-get >/dev/null || stop "Docker with Compose is missing." \
    "Install both as described on $GUIDE and run this again."
  engine=
  command -v docker >/dev/null || engine=$(offered docker.io)
  compose=$(offered docker-compose-plugin docker-compose-v2 docker-compose)
  buildx=$(offered docker-buildx-plugin docker-buildx)
  if [ -z "$compose" ] || { [ -z "$engine" ] && ! command -v docker >/dev/null; }; then
    stop "your system has no packages with a Docker that is new enough." \
      "Install Docker as described on $GUIDE and run this again."
  fi
  # Unquoted, so that a package that is not needed leaves no empty argument.
  # shellcheck disable=SC2086
  install_packages "The station runs in Docker, and something is missing for it." $engine $compose $buildx
}

no_engine_in_wsl() {
  stop "Docker does not answer in this WSL distribution." \
    "- With Rancher Desktop: start it. In its Preferences choose the container engine" \
    "  \"dockerd (moby)\", and under WSL, Integrations turn on this distribution." \
    "- Without it: start install.cmd in Windows, which helps you to install it." \
    "Then run this again."
}

docker_answers() {
  local problem
  problem=$(docker info 2>&1 >/dev/null) && return
  case "$problem" in
  *"ermission denied"*)
    root=1
    say "Docker may only be used by root, so this uses sudo and may ask for your password."
    sudo docker info >/dev/null || stop "Docker does not answer to root either."
    say "You can add yourself to the group \"docker\" instead. Later commands then need no sudo, but"
    say "every program that you run can then act as root on this computer."
    if ask "Add ${USER:-$(id -un)} to the group docker?" n n; then
      sudo usermod -aG docker "${USER:-$(id -un)}"
      say "Done. It counts from the next time you log in."
    fi
    ;;
  *)
    if [ -n "$wsl" ] && ! command -v dockerd >/dev/null; then no_engine_in_wsl; fi
    command -v systemctl >/dev/null || stop "Docker does not answer. Start it, and run this again."
    say "Docker is installed and not running."
    ask "Start it now, and whenever this computer starts?" n || stop "Docker is not running."
    sudo systemctl enable --now docker
    if ! docker info >/dev/null 2>&1; then docker_answers_after_start; fi
    ;;
  esac
}

docker_answers_after_start() {
  sudo docker info >/dev/null 2>&1 || stop "Docker did not start. Look at: sudo systemctl status docker"
  root=1
}

docker_suits() {
  case "$(d info --format '{{.SecurityOptions}}')" in
  *rootless*) stop "this is a rootless Docker, which cannot give the station the HackRF." \
    "Install the normal one: $GUIDE" ;;
  esac
}
