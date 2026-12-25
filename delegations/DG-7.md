```json
{
  "id": "DG-7",
  "date": "2026-12-25",
  "from": "resolver",
  "to": "operator",
  "task": "Decide the owner questions left after the audit of 2026-12-24 and implement the decisions",
  "boundaries": "decisions recorded with rationale in docs/reviews/2026-12-25-owner-decisions.md, each reversible; requirements change through sync-self; no release tag, no version bump, no history rewrite, no force push; frozen aspects stay frozen except the stub flag on one check",
  "expected_return": "decisions recorded, code and graph consistent with them, CI green, merged to master",
  "status": "done",
  "result": "GREEN: fifteen questions decided and recorded in docs/reviews/2026-12-25-owner-decisions.md; the decisions are implemented in PR #26. The release tag v0.1.0 is left to the owner.",
  "result_commit": "8efb23e"
}
```

## Task

Owner's grant, verbatim (chat, 2026-12-25), in answer to a numbered list of fifteen questions with options and
recommendations: «реши сам оставшиеся вопросы».

Scope: those fifteen questions. The grant is explicit and per-campaign (`R-trust-anchor-delegation-explicit-only`).
Publishing a release and rewriting history are irreversible, so the operator prepares them at most and leaves the act
to the owner.

## Result

GREEN: fifteen questions decided and recorded in docs/reviews/2026-12-25-owner-decisions.md; the decisions are implemented in PR #26. The release tag v0.1.0 is left to the owner.
