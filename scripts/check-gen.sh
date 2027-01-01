#!/usr/bin/env bash
# Regenerate every committed projection and fail if the tree changes.
# Exit 0: nothing changes. Exit 3: something does, and $PATCH_OUT holds the whole
# difference (apply with `git apply`): a further run would add nothing to it. Exit 1:
# the generation failed or never settled, and there is no patch.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

self=domains/hotam-spec-self
git_dir=$(git rev-parse --absolute-git-dir)
patch=${PATCH_OUT:-$git_dir/regen.patch}
index=$git_dir/check-gen-index
tools=$(mktemp -d)
final=
finish() {
	local code=$?
	rm -rf "$index" "$index.lock" "$tools" "$patch.part"
	# 3 is a promise of this script, not a code some tool happened to fail with.
	if [ "$code" = 3 ] && [ -z "$final" ]; then exit 1; fi
}
trap finish EXIT
rm -f "$patch" # of an earlier run

# Whole working tree (new and deleted files too) as a tree id; the real index is untouched.
snapshot() {
	# Joined: inside $(...) bash goes on after a failed line, and an old index reads as a tree.
	GIT_INDEX_FILE=$index git read-tree HEAD &&
		GIT_INDEX_FILE=$index git add -A &&
		GIT_INDEX_FILE=$index git write-tree
}

pinned_date() {
	{ grep -oE '^<!-- hotam-publication-date: [0-9]{4}-[0-9]{2}-[0-9]{2}' "$1/docs/gen/live-state.md" || true; } |
		head -n 1 | grep -oE '[0-9]{4}-[0-9]{2}-[0-9]{2}' || true
}

# Built once: every pass runs it several times. HOTAM names another one (a test does).
if [ -z "${HOTAM:-}" ]; then
	HOTAM=$tools/hotam$(go env GOEXE)
	go build -o "$HOTAM" ./cmd/hotam
fi
hotam() { "$HOTAM" "$@"; }

# --spec first, plain last: ordinary files stay in plain mode.
regen() {
	local domain=$1 today=$2
	shift 2
	if [ -f "$domain/docs/gen/SPEC.md" ]; then
		hotam gen-spec --spec --domain "$domain" --today "$today" "$@" >/dev/null
	fi
	hotam gen-spec --domain "$domain" --today "$today" "$@" >/dev/null
}

self_date=$(pinned_date $self)
if [ -z "$self_date" ]; then
	echo "cannot read the committed today-date from $self/docs/gen/live-state.md" >&2
	exit 1
fi

before=$(snapshot)

sync_date=$(date +%F)
report=$(hotam sync-self --domain $self --today "$sync_date")
printf '%s\n' "$report"
if ! grep -q '^no differences:' <<<"$report"; then
	if [ -z "${CI:-}" ]; then
		echo "requirements differ from graph.json: read the diff above and run sync-self yourself" >&2
		exit 1
	fi
	hash=$(sed -n 's/^diff-hash: //p' <<<"$report")
	hotam sync-self --domain $self --today "$sync_date" --confirm-hash "$hash"
fi

prev=$(snapshot)
last=$prev converged=
for pass in 1 2 3; do
	echo "gen-spec pass $pass"
	regen $self "$self_date" --claude-md CLAUDE.md
	after=$(snapshot)
	if [ "$after" = "$prev" ]; then
		converged=1
		break
	fi
	last=$prev prev=$after
done

if [ -z "$converged" ]; then
	echo "gen-spec did not converge in 3 passes; the last one still changed:" >&2
	git diff --name-status "$last" "$prev" >&2
	exit 1
fi
if [ "$before" != "$prev" ]; then
	git diff --binary "$before" "$prev" >"$patch.part"
	echo "Stale generated files:"
	git diff --name-status "$before" "$prev"
	mv "$patch.part" "$patch"
	final=1
	exit 3
fi
echo "check-gen: regeneration changes nothing"
