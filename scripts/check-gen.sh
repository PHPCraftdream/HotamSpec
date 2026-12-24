#!/usr/bin/env bash
# Regenerate every committed projection and fail if the tree changes.
# The difference is left in $PATCH_OUT (apply with `git apply`).
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

self=domains/hotam-spec-self
dev=domains/hotam-dev
git_dir=$(git rev-parse --absolute-git-dir)
patch=${PATCH_OUT:-$git_dir/regen.patch}
index=$git_dir/check-gen-index
trap 'rm -f "$index"' EXIT

# Whole working tree (new and deleted files too) as a tree id; the real index is untouched.
snapshot() {
	GIT_INDEX_FILE=$index git read-tree HEAD
	GIT_INDEX_FILE=$index git add -A
	GIT_INDEX_FILE=$index git write-tree
}

pinned_date() {
	{ grep -oE '^- \*\*generated:\*\* [0-9]{4}-[0-9]{2}-[0-9]{2}' "$1/docs/gen/live-state.md" || true; } |
		head -n 1 | grep -oE '[0-9]{4}-[0-9]{2}-[0-9]{2}' || true
}

hotam() { go run ./cmd/hotam "$@"; }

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
dev_date=$(pinned_date $dev)
dev_date=${dev_date:-$self_date}

before=$(snapshot)
hotam apply-proposal --batch proposals/task102-hotam-dev-blocked-on --domain $dev --today 2026-12-24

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
converged=
for pass in 1 2 3; do
	echo "gen-spec pass $pass"
	regen $self "$self_date" --claude-md CLAUDE.md
	regen $dev "$dev_date"
	after=$(snapshot)
	if [ "$after" = "$prev" ]; then
		converged=1
		break
	fi
	prev=$after
done

rm -f "$patch"
status=0
if [ "$before" != "$prev" ]; then
	git diff --binary "$before" "$prev" >"$patch"
	echo "Stale generated files:"
	git diff --name-status "$before" "$prev"
	status=1
fi
if [ -z "$converged" ]; then
	echo "gen-spec did not converge in 3 passes" >&2
	status=1
fi
[ $status = 0 ] && echo "check-gen: regeneration changes nothing"
exit $status
