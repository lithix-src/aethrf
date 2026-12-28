#!/bin/sh
# Brings this folder to the newest state of main, and loses nothing: if that is not possible without
# touching your own changes, it says why and leaves everything as it was. `task update` runs it.
set -eu

stop() {
	printf '\nNot updated: %s\n' "$1" >&2
	shift
	[ $# -eq 0 ] || printf '%s\n' "$@" >&2
	exit 1
}

# What the notes and the changelog say about upgrading, for what is new since $1.
upgrading() {
	git diff --name-only --diff-filter=AM "$1" HEAD -- changes | while read -r note; do
		[ "$note" = changes/README.md ] || awk '/^## /{ on = /^## Upgrading/; next } on && NF' "$note"
	done
	if ! git diff --quiet "$1" HEAD -- CHANGELOG.md; then
		echo '- There is a new release. Read "Upgrading" in CHANGELOG.md.'
	fi
}

main() {
	git rev-parse --git-dir >/dev/null 2>&1 || stop "this folder is not a clone made with git."
	cd "$(git rev-parse --show-toplevel)"
	changed=$(git status --porcelain --untracked-files=no)
	[ -z "$changed" ] || stop "you changed files of AetherRF here, and they are not committed:" "$changed" \
		"Commit them on a branch, or set them aside with \"git stash\". Then run this again."
	was=$(git rev-parse HEAD)
	branch=$(git branch --show-current)
	[ -n "$branch" ] || [ -n "$(git for-each-ref --contains HEAD)" ] ||
		stop "there are commits here that are on no branch." "Keep them with \"git branch NAME\". Then run this again."

	echo "Looking for the newest main."
	git fetch --quiet origin main || stop "the repository could not be reached. The reason is above."
	new=$(git rev-parse FETCH_HEAD)
	if git show-ref --verify --quiet refs/heads/main; then
		own=$(git rev-list --count "$new..refs/heads/main")
		[ "$own" = 0 ] || stop "main has $own commits of its own here, which are not on GitHub." \
			"Move them to a branch: \"git branch NAME main\", then \"git switch main\" and" \
			"\"git reset --keep origin/main\". Then run this again."
	fi

	# Both ways refuse to replace a file that git does not know. Nothing has changed then.
	if [ "$branch" = main ]; then
		git merge --quiet --ff-only "$new" || stop "git refused. The reason is above."
	else
		git switch --quiet --detach "$new" || stop "git refused. The reason is above."
		if ! git branch --force main "$new" >/dev/null || ! git switch --quiet main; then
			if [ -n "$branch" ]; then git switch --quiet "$branch"; else git switch --quiet --detach "$was"; fi
			stop "git refused. The reason is above."
		fi
		echo "You were on ${branch:-$(git describe --tags --always "$was")}. It is still there: this folder is on main now."
	fi

	if [ "$was" = "$new" ]; then
		echo "This folder already is the newest main."
		return
	fi
	echo "New commits: $(git rev-list --count "$was..$new"), from $(git describe --tags --always "$was") to $(git describe --tags --always)."
	news=$(upgrading "$was")
	[ -z "$news" ] || printf '\nTo know when upgrading:\n%s\n\n' "$news"
}

# Read as a whole before it runs, because an update replaces this file.
main
exit
