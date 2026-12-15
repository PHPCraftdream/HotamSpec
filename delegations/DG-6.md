```json
{
  "id": "DG-6",
  "date": "2026-12-15",
  "from": "resolver",
  "to": "operator",
  "task": "Decide whether the compaction and session-start hooks run hotam gen-spec (R-post-compact-regen-from-substrate, R-operator-prompt-loaded-at-session-start)",
  "boundaries": "decision recorded with rationale here, reversible; graph change through sync-self; no release tag, no history rewrite, no force push",
  "expected_return": "decision recorded, graph and hooks consistent with it, check-gen identical, affected tests green",
  "status": "done",
  "result": "GREEN: gen-spec is not wired into any hook. Both requirements REJECTED, REPLACES by R-claude-md-current; continuity across compaction is carried by the checkpoint hooks (.claude/hooks/checkpoint.sh, commit fe98ce9), whose after-compaction instruction now also says when to regenerate by hand.",
  "result_commit": "fe98ce9"
}
```

## Task

Owner's grant, verbatim (chat, 2026-12-15), answering whether the new compaction hooks should also run
`hotam gen-spec`: «Прими сам мудрое решение».

Scope: the two SETTLED requirements that asked for a host hook running `hotam gen-spec` after compaction
(R-post-compact-regen-from-substrate) and before a session's first turn (R-operator-prompt-loaded-at-session-start).
The grant is explicit and per-question (`R-trust-anchor-delegation-explicit-only`).

## Decision

Do not run `hotam gen-spec` from any hook. Both requirements are REJECTED, REPLACES by `R-claude-md-current`.

Why:

1. Their premise no longer holds. The host re-reads CLAUDE.md from disk when it compacts and when a session starts,
   and the committed crystal is byte-identical to a fresh render at every commit (`R-claude-md-current`,
   `check_domain_claude_md_current`, the CI `gen-spec-idempotency` job). A session therefore never loads a crystal
   older than the last commit.
2. The crystal can be stale only between an edit and its regen. In that window an automatic gen-spec does harm:
   it rewrites generated files while a test run or check-gen holds the tree (the memo keys and the final run depend on
   the tree staying still), it builds an engine that may be half-edited, and it changes generated files the operator
   did not ask to regenerate.
3. A regen at every session start costs a diagnosis run (about 25 s, more with a cold build cache) before the first turn.

What carries the intent instead: the checkpoint hooks in `.claude/settings.json` (commit fe98ce9) save a snapshot
before compaction, keep the summary beside it, and after compaction tell the session to read it and to run
`hotam gen-spec` by hand if it changed the engine or the graph since the last regen and nothing holds the tree.

Reversal marker: if the host stops re-reading CLAUDE.md on compaction, or the crystal starts drifting between commits
in practice, reopen this with a hook that regenerates only when no test run or check-gen holds the tree.

## Result

GREEN: gen-spec is not wired into any hook. Both requirements REJECTED, REPLACES by R-claude-md-current; continuity
across compaction is carried by the checkpoint hooks (.claude/hooks/checkpoint.sh, commit fe98ce9), whose
after-compaction instruction now also says when to regenerate by hand.
