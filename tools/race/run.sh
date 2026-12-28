#!/bin/sh
# Runs every test with the race detector: first all packages but one, then the scenarios in
# four parts at once, because one after the other they reach the 10 minutes that Go gives a
# package. It fails if a test is in no part, or did not say how it ended.
set -u
split=tests/scenario
parts=4

cd "$(dirname "$0")/../.." || exit 1
work=$(mktemp -d) || exit 1
trap 'rm -rf "$work"' EXIT
trap 'exit 130' INT TERM
fail() { echo "race: $*" >&2; exit 1; }

go list ./... > "$work/packages" || fail "cannot list the packages"
grep -v "/$split\$" "$work/packages" > "$work/others"
[ "$(wc -l < "$work/others")" -eq "$(($(wc -l < "$work/packages") - 1))" ] || fail "$split is not a package here"

# The scenarios run also if another package fails, so that one run shows everything. Reading made-up
# television takes most of the 10 minutes that Go gives a package, so there are 20 here.
failed=0
xargs go test -race -count=1 -timeout=20m < "$work/others" || { failed=1; echo "race: a test failed in all but the scenarios" >&2; }

go test -race -c -o "$work/program" "./$split" || fail "cannot build $split"
cd "$split" || exit 1 # The tests read files next to them, as with "go test".
"$work/program" -test.list . > "$work/listed" || fail "cannot list the tests of $split"
grep -E '^(Test|Example|Fuzz)' "$work/listed" | sort > "$work/tests" # Without benchmarks, like "go test".
[ "$(wc -l < "$work/tests")" -ge "$parts" ] || fail "$split has hardly any test"

part() {
  # Neighbors go to different parts, because the tests of one scenario take similarly long.
  names=$(awk -v n="$parts" -v i="$1" 'NR % n == i - 1' "$work/tests" | paste -sd '|' -)
  start=$(date +%s)
  if "$work/program" -test.v -test.timeout=10m -test.run "^($names)\$" > "$work/out$1" 2>&1; then
    echo "ok  	$split, part $1 of $parts	$(($(date +%s) - start))s"
  else
    cat "$work/out$1"
    echo "FAIL	$split, part $1 of $parts"
    : > "$work/failed"
  fi
}
for i in $(seq "$parts"); do part "$i" & done
wait

# The name of a part of a test has a "/" and does not match.
cat "$work"/out* | grep -oE -e '--- (PASS|FAIL|SKIP): [A-Za-z0-9_]+ \(' | awk '{ print $3 }' | sort > "$work/ended"
if ! diff "$work/tests" "$work/ended" > "$work/apart"; then
  echo "race: these tests of $split did not end exactly once:" >&2
  grep '^[<>]' "$work/apart" >&2
  failed=1
fi
[ -e "$work/failed" ] && failed=1
[ "$failed" -eq 0 ] || fail "failed, see above"
echo "ok  	$split: all $(wc -l < "$work/tests" | tr -d ' ') tests ended"
