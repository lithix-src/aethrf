#!/bin/sh
# Lists the branches and deletes the merged ones, for `task branch:…`. A branch is merged when main
# has every one of its commits, so deleting it loses nothing. See docs/RELEASES.md, "Branches".
set -eu

fail() { echo "branch: $*" >&2; exit 1; }
merged() { git merge-base --is-ancestor "$1" refs/remotes/origin/main; }

action=${1:-}
case $action in list|clean) ;; *) fail "use list or clean" ;; esac

[ "$(git rev-parse --is-shallow-repository)" = false ] ||
  fail "this copy has only the newest commits, so it cannot tell what is merged. Run: git fetch --unshallow"

git fetch --quiet --prune origin '+refs/heads/*:refs/remotes/origin/*'

# "commit name" of each branch in $1, without the first $2 parts of its name.
branches() {
  git for-each-ref "$1" --format="%(objectname) %(refname:lstrip=$2)" | grep -Ev ' (HEAD|main)$' || true
}

describe() {
  while read -r commit name; do
    n=$(git rev-list --count "refs/remotes/origin/main..$commit")
    case $n in
      0) say="all of it is in main" ;;
      1) say="1 commit that main does not have" ;;
      *) say="$n commits that main does not have" ;;
    esac
    echo "  $name: $say, last one $(git log -1 --format=%cs "$commit")"
  done
}

if [ "$action" = list ]; then
  echo "On GitHub:"
  branches refs/remotes/origin 3 | describe
  echo "In this copy:"
  branches refs/heads 2 | describe
  exit
fi

# The commit goes along, so GitHub refuses if somebody pushed in the meantime.
set --
while read -r commit name; do
  if [ -n "$name" ] && merged "$commit"; then
    set -- "$@" "--force-with-lease=refs/heads/$name:$commit" ":refs/heads/$name"
  fi
done <<END
$(branches refs/remotes/origin 3)
END
if [ $# -gt 0 ]; then git push origin "$@"; else echo "GitHub has no merged branch."; fi

current=$(git branch --show-current)
branches refs/heads 2 | while read -r commit name; do
  if [ "$name" != "$current" ] && merged "$commit"; then
    git branch -D "$name" || echo "$name stays, because it is in use." # Such as in another worktree.
  fi
done
