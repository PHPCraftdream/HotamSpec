```json
{
  "id": "DG-6",
  "date": "2026-12-15",
  "from": "resolver",
  "to": "operator",
  "task": "Decide whether the compaction and session-start hooks run hotam gen-spec (R-post-compact-regen-from-substrate, R-operator-prompt-loaded-at-session-start)",
  "boundaries": "decision recorded with rationale here, reversible; graph change through sync-self; no release tag, no history rewrite, no force push",
  "expected_return": "decision recorded, graph consistent with it, check-gen identical, affected tests green",
  "status": "done",
  "result": "GREEN: gen-spec is not wired into any hook. Both requirements REJECTED, REPLACES by R-claude-md-current. The checkpoint hooks of commit fe98ce9 were removed the same day at the owner's word; regeneration after an edit stays a deliberate step of the LAND loop.",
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

What carries the intent instead: regeneration stays a deliberate step. After an edit the session runs
`hotam gen-spec` by hand, as the LAND step prescribes, once no test run or check-gen holds the tree.

Update, same day: the checkpoint hooks of commit fe98ce9 were removed at the owner's word, verbatim: «давай удалим
все хуки - оин только тормозят работу вопросами - работай в обычном режиме». The decision above does not depend on
them.

Reversal marker: if the host stops re-reading CLAUDE.md on compaction, or the crystal starts drifting between commits
in practice, reopen this with a hook that regenerates only when no test run or check-gen holds the tree.

## Result

GREEN: gen-spec is not wired into any hook. Both requirements REJECTED, REPLACES by R-claude-md-current. The checkpoint
hooks of commit fe98ce9 were removed the same day at the owner's word; regeneration after an edit stays a deliberate
step of the LAND loop.
