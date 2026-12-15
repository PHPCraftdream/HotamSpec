#!/usr/bin/env bash
# Checkpoints around context compaction, for Claude Code sessions in this
# repository (wired in .claude/settings.json).
#
#   checkpoint.sh pre-compact    PreCompact hook. Saves a snapshot of the work
#                                (git state, running commands, the latest user
#                                requests) under .claude/checkpoints/ and prints
#                                instructions that the compaction summary must
#                                carry a checkpoint section.
#   checkpoint.sh post-compact   PostCompact hook. Appends the summary the
#                                compaction produced to that snapshot.
#   checkpoint.sh after-compact  SessionStart hook, matcher "compact". Points the
#                                resumed session at the newest snapshot and asks
#                                for the narrative checkpoint in docs/checkpoints/.
#
# The snapshots stay on this machine: the directory ignores itself in git.
# The hook never stands in the way of compaction: it always exits 0.

set -u

root="${CLAUDE_PROJECT_DIR:-$(pwd)}"
dir="$root/.claude/checkpoints"
keep=20

section() { printf '\n## %s\n\n```\n' "$1"; }
endsection() { printf '```\n'; }

# The latest messages the user typed, newest first, read backwards from the
# transcript; tool results, reminders and command wrappers are left out.
latest_requests() {
  local transcript="$1"
  [ -r "$transcript" ] || return 0
  tac "$transcript" | jq -R -r '
    fromjson?
    | select(.type == "user" and (.isMeta | not) and (.isCompactSummary | not))
    | .message.content
    | if type == "string" then [.] else map(select(.type == "text") | .text) end
    | map(select(startswith("<") | not)) | join("\n")
    | select(length > 0)
    | "- " + (gsub("\\s+"; " ") | .[0:500])' 2>/dev/null | head -n 3
}

snapshot() {
  local input="$1" trigger session transcript stamp file
  trigger="$(printf '%s' "$input" | jq -r '.trigger // "unknown"' 2>/dev/null)"
  session="$(printf '%s' "$input" | jq -r '.session_id // ""' 2>/dev/null)"
  transcript="$(printf '%s' "$input" | jq -r '.transcript_path // ""' 2>/dev/null)"
  stamp="$(date -u +%Y-%m-%d-%H%M%S)"
  file="$dir/$stamp-${trigger:-unknown}.md"

  mkdir -p "$dir" || return 1
  [ -f "$dir/.gitignore" ] || printf '*\n' > "$dir/.gitignore"

  {
    printf '# Pre-compaction snapshot: %s UTC (%s)\n\n' "$(date -u '+%Y-%m-%d %H:%M:%S')" "$trigger"
    printf 'session: %s\ntranscript: %s\n' "$session" "$transcript"

    printf '\n## Latest user requests (newest first)\n\n'
    latest_requests "$transcript"

    section "Git: branch, HEAD, upstream"
    git -C "$root" status --short --branch | head -n 1
    git -C "$root" log -1 --format='HEAD %h %s (%cr)'
    endsection

    section "Git: changes (first 80 lines)"
    git -C "$root" status --short | head -n 80
    endsection

    section "Git: staged diff stat"
    git -C "$root" diff --cached --stat | tail -n 40
    endsection

    section "Git: unstaged diff stat"
    git -C "$root" diff --stat | tail -n 40
    endsection

    section "Git: recent commits"
    git -C "$root" log --oneline -10
    endsection

    section "Git: stashes and worktrees"
    git -C "$root" stash list | head -n 10
    git -C "$root" worktree list
    endsection

    section "Running builds and tests"
    ps -eo pid=,etime=,args= | grep -E '(go (test|build|run|vet)|make |hotam |\.test( |$))' \
      | grep -v -E 'grep -E|checkpoint\.sh' | cut -c1-220 | head -n 20
    endsection
  } > "$file" 2>/dev/null

  # Keep the newest snapshots only.
  ls -1t "$dir"/*.md 2>/dev/null | tail -n +$((keep + 1)) | while read -r old; do rm -f "$old"; done

  [ -s "$file" ] && printf '%s' "${file#"$root"/}"
}

pre_compact() {
  local input path
  input="$(cat 2>/dev/null || true)"
  path="$(snapshot "$input")"
  # Plain text on stdout is added to the compaction instructions.
  cat <<EOF
Checkpoint before compaction. A snapshot of this session's state (git, running builds and tests, the user's latest requests) was saved to ${path:-<not saved>}.
End the summary with a section titled "Checkpoint" that states:
1. the active goal, and the user's latest request in their own words;
2. work in flight: background commands with their output files, and what to do when each finishes;
3. changes not yet committed or pushed, and whether they were verified;
4. the exact next step;
5. the snapshot path ${path:-(none)}.
EOF
}

newest_snapshot() { ls -1t "$dir"/*.md 2>/dev/null | head -n 1; }

# PostCompact: keep the summary the compaction produced beside the state it
# summarized, so the snapshot alone is a whole checkpoint.
post_compact() {
  local input newest summary
  input="$(cat 2>/dev/null || true)"
  newest="$(newest_snapshot)"
  [ -n "$newest" ] || return 0
  summary="$(printf '%s' "$input" | jq -r '.compact_summary // empty' 2>/dev/null)"
  [ -n "$summary" ] || return 0
  printf '\n## Compaction summary\n\n%s\n' "$summary" >> "$newest"
}

after_compact() {
  local newest context
  cat > /dev/null 2>&1 || true
  newest="$(newest_snapshot)"
  [ -n "$newest" ] || return 0
  context="Context was just compacted. The pre-compaction snapshot is ${newest#"$root"/} (the state before compaction, then the summary). Read it before continuing and check the summary against it: branch, uncommitted work, running builds and tests, the user's latest request. Then write the narrative checkpoint: docs/checkpoints/YYYY-MM-DD-HHMM.md in the format of the newest entry there, plus a row at the top of docs/checkpoints/INDEX.md, and commit it with the next commit. If you changed the engine or a graph since the last gen-spec, run gen-spec before relying on CLAUDE.md. While a test run or check-gen is running in the main tree, the tree is frozen: do both once they finish."
  jq -n --arg c "$context" '{hookSpecificOutput: {hookEventName: "SessionStart", additionalContext: $c}}'
}

case "${1:-}" in
  pre-compact) pre_compact 2>/dev/null ;;
  post-compact) post_compact 2>/dev/null ;;
  after-compact) after_compact 2>/dev/null ;;
esac
exit 0
