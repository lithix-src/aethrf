#!/bin/sh
# Runs every test with the race detector: first all packages but the longest, then each of those
# in parts at once, because one after the other their tests reach the 10 minutes that Go gives a
# package. It fails if a test is in no part, or did not say how it ended.
set -u
# The radio's package has only two parts, because its programs have deadlines of seconds. Television
# and the pictures have one: their tests already use every processor, and only must not share them.
split="tests/scenario:8 internal/receiver/hackrf:2 internal/atsc:1 internal/sstv:1"

cd "$(dirname "$0")/../.." || exit 1
work=$(mktemp -d) || exit 1
trap 'rm -rf "$work"' EXIT
trap 'exit 130' INT TERM
fail() { echo "race: $*" >&2; exit 1; }

go list ./... > "$work/packages" || fail "cannot list the packages"
cp "$work/packages" "$work/others"
for one in $split; do
  grep -v "/${one%:*}\$" "$work/others" > "$work/left"
  [ "$(wc -l < "$work/left")" -eq "$(($(wc -l < "$work/others") - 1))" ] || fail "${one%:*} is not a package here"
  mv "$work/left" "$work/others"
done

# The parts run also if another package fails, so that one run shows everything.
failed=0
xargs go test -race -count=1 < "$work/others" || { failed=1; echo "race: a test failed in all but the scenarios, the radio and television" >&2; }

part() { # Of a package with so many parts, one.
  # Neighbors go to different parts, because the tests of one scenario take similarly long.
  names=$(awk -v n="$2" -v i="$3" 'NR % n == i - 1' "$work/tests" | paste -sd '|' -)
  start=$(date +%s)
  if "$work/program" -test.v -test.timeout=10m -test.run "^($names)\$" > "$work/out$3" 2>&1; then
    echo "ok  	$1, part $3 of $2	$(($(date +%s) - start))s"
  else
    cat "$work/out$3"
    echo "FAIL	$1, part $3 of $2"
    : > "$work/failed"
  fi
}

in_parts() { # A package, and how many parts.
  rm -f "$work"/out*
  go test -race -c -o "$work/program" "./$1" || fail "cannot build $1"
  home=$PWD
  cd "$1" || exit 1 # The tests read files next to them, as with "go test".
  "$work/program" -test.list . > "$work/listed" || fail "cannot list the tests of $1"
  grep -E '^(Test|Example|Fuzz)' "$work/listed" | sort > "$work/tests" # Without benchmarks, like "go test".
  count=$(wc -l < "$work/tests")
  [ "$count" -gt 0 ] || fail "$1 has no test"
  parts=$2
  [ "$count" -ge "$parts" ] || parts=$((count))
  # Four at a time. With more parts than that, none gets close to its 10 minutes.
  for i in $(seq "$parts"); do
    part "$1" "$parts" "$i" &
    [ $((i % 4)) -ne 0 ] || wait
  done
  wait
  cd "$home" || exit 1

  # The name of a part of a test has a "/" and does not match.
  cat "$work"/out* | grep -oE -e '--- (PASS|FAIL|SKIP): [A-Za-z0-9_]+ \(' | awk '{ print $3 }' | sort > "$work/ended"
  if ! diff "$work/tests" "$work/ended" > "$work/apart"; then
    echo "race: these tests of $1 did not end exactly once:" >&2
    grep '^[<>]' "$work/apart" >&2
    failed=1
  else
    echo "$1: all $(wc -l < "$work/tests" | tr -d ' ') tests ended"
  fi
}
for one in $split; do in_parts "${one%:*}" "${one#*:}"; done

[ -e "$work/failed" ] && failed=1
[ "$failed" -eq 0 ] || fail "failed, see above"
echo "ok  	every test ended"
