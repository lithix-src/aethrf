#!/bin/sh
# Has GitHub refuse to move or delete a version tag, for `task release:protect`. Running it again
# changes the same rule. See docs/RELEASES.md, "A version never changes".
set -eu

name="Version tags never change"
api() { sh "$(dirname "$0")/gh.sh" run api "$@"; }

id=$(api "repos/{owner}/{repo}/rulesets" --jq ".[] | select(.name == \"$name\") | .id")
if [ -n "$id" ]; then set -- PUT "/$id"; else set -- POST ""; fi

api --method "$1" "repos/{owner}/{repo}/rulesets$2" --input - >/dev/null <<END
{
  "name": "$name",
  "target": "tag",
  "enforcement": "active",
  "bypass_actors": [],
  "conditions": {"ref_name": {"include": ["refs/tags/v*"], "exclude": []}},
  "rules": [{"type": "update"}, {"type": "deletion"}]
}
END
# The same for a release page with files, if somebody ever makes one for a version.
api --method PUT "repos/{owner}/{repo}/immutable-releases" >/dev/null
echo "Every tag that begins with v is locked: GitHub refuses to move or delete it."
