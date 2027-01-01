#!/usr/bin/env bash
# The patch a pull request is offered when check-gen.sh found its merge stale.
#   branch-patch.sh <branch commit> <patch of the merge> <where to put the patch>
# The patch of the merge fits the branch only if both are one tree. A branch behind its
# base gets a patch of its own. No patch is better than one of another tree: on any
# failure nothing is left at the third path.
set -euo pipefail
head=$1 merged=$2 out=$3
rm -f "$out"

git fetch --quiet --depth=1 origin "$head"
same=0
git diff --quiet HEAD "$head" || same=$?
case $same in
0)
	[ -s "$merged" ]
	trap 'rm -f "$out.part"' EXIT
	cp "$merged" "$out.part"
	mv "$out.part" "$out"
	exit
	;;
1) ;;
*)
	echo "::error::cannot compare the merge with the branch" >&2
	exit 1
	;;
esac

work=$(mktemp -d)
trap 'rm -rf "$work"; git worktree prune' EXIT
git worktree add --quiet --detach "$work/branch" "$head"
code=0
(cd "$work/branch" && PATCH_OUT=$work/regen.patch bash scripts/check-gen.sh) || code=$?
case $code in
0) echo "::error::The branch is fresh by itself and stale together with its base: merge the base into it and regenerate." ;;
3)
	[ -s "$work/regen.patch" ]
	mv "$work/regen.patch" "$out"
	;;
*)
	echo "::error::The branch could not be regenerated" >&2
	exit 1
	;;
esac
