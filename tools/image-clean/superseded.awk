# Prints the build cache that earlier builds of AetherRF left, one "ID megabytes" per line, in an order in
# which it can be removed. Reads the Dockerfiles and then `docker buildx du --verbose`.
#
# Docker does not say which project a record belongs to. One is ours if it names one of our own files, or
# if everything that builds on it is ours. A step that ran again has a newer record with the same text.

function squeeze(text) { gsub(/\\|[ \t]/, "", text); return text }

function megabytes(text, n) {
	n = text + 0
	if (text ~ /GB$/) return n * 1000
	if (text ~ /MB$/) return n
	return 0
}

# What the step does, without its number and stage: "[build 5/8] COPY cmd ./cmd". The configuration is the
# same step whichever file it comes from.
function step(text) {
	sub(/^\[[^]]*\] /, "", text)
	sub(/^COPY .* \/etc\/aetherrf\/aetherrf\.yaml$/, "COPY /etc/aetherrf/aetherrf.yaml", text)
	return text
}

# Downloaded images and copies of the working folder are never ours to remove.
function is_step(text) { return text ~ /^(mount \/ from exec |\[[^]]*[0-9]+\/[0-9]+\] )/ }

function names_ours(text) {
	return text ~ /\/out\/aetherrf|\/usr\/bin\/aetherrf|tools\/aetherrf-rx|\/src\/aetherrf-speech|\/usr\/(share|lib)\/aetherrf|\/etc\/aetherrf\/aetherrf\.yaml|\/aetherrf-(tools|tests|models|out)|exec aetherrf check-config/
}

# A COPY is compared by its target, because a variable in its source is already filled in.
function in_dockerfile(text, words, n) {
	if (sub(/^mount \/ from exec \/bin\/sh -c /, "", text)) return index(dockerfile, squeeze(text))
	if (text ~ /^COPY /) { n = split(text, words, " "); return index(dockerfile, words[n]) }
	return 1
}

FNR == 1 { file++ }
file < ARGC - 1 { dockerfile = dockerfile squeeze($0); next }

/^ID:/ { id = $2; ids[++count] = id; next }
/^Parents?:/ { for (i = 2; i <= NF; i++) parents[id] = parents[id] " " $i; next }
/^ - / { parents[id] = parents[id] " " $2; next }
/^Created at:/ { sub(/^Created at:[ \t]*/, ""); created[id] = $0; next }
/^Size:/ { size[id] = megabytes($2); next }
/^Description:/ { sub(/^Description:[ \t]*/, ""); text[id] = $0; next }

END {
	for (i = 1; i <= count; i++) {
		n = split(parents[ids[i]], list, " ")
		for (j = 1; j <= n; j++) children[list[j]]++
	}

	# Ours by name, then whatever only ours build on, until nothing more is found.
	do {
		found = 0
		for (i = 1; i <= count; i++) {
			id = ids[i]
			if (ours[id] || !is_step(text[id])) continue
			if (!names_ours(text[id]) && !(children[id] && our_children[id] == children[id])) continue
			ours[id] = found = 1
			n = split(parents[id], list, " ")
			for (j = 1; j <= n; j++) our_children[list[j]]++
		}
	} while (found)

	for (i = 1; i <= count; i++) {
		id = ids[i]; key = step(text[id])
		if (ours[id] && created[id] > created[newest[key]]) newest[key] = id
	}

	do {
		found = 0
		for (i = 1; i <= count; i++) {
			id = ids[i]; key = step(text[id])
			if (!ours[id] || gone[id] || children[id]) continue
			if (newest[key] == id && in_dockerfile(key)) continue
			gone[id] = found = 1
			printf "%s %d\n", id, size[id]
			n = split(parents[id], list, " ")
			for (j = 1; j <= n; j++) children[list[j]]--
		}
	} while (found)
}
