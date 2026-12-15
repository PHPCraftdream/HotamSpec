# Contributing to HotamSpec

Thank you for your interest in contributing!

## How to contribute

1. **Fork the repository** and create your branch from `master`.
2. **Build the CLI**: `go build -o bin/hotam ./cmd/hotam` (or `go run ./cmd/hotam <command>` without building).
3. **Make your changes** -- follow the patterns below.
4. **Run the full test suite**: `go test ./...` and `go vet ./...` -- all must pass. `go test -race ./...` is recommended for concurrency-sensitive changes.
5. **Regenerate docs**: `go run ./cmd/hotam gen-spec --domain <path>` -- commit the regenerated files.
6. **Open a Pull Request** with a clear description.

## Development workflow

### The closed loop

All changes to a domain graph (`domains/*/graph.json`) go through `hotam apply-proposal`. **`graph.json` is never hand-edited** -- it is a generated/managed artifact, and direct edits will be lost or rejected by invariant checks.

1. Run `hotam what-now --domain <path>` to find the top-priority action.
2. Construct a JSON proposal (`ProposedRequirement` / `ProposedConflictTransition` / `ProposedRejection` / `ProposedEntityType` / ...) -- field reference: `docs/PROPOSAL-REFERENCE.md`.
3. Apply: `hotam apply-proposal proposal.json --domain <path> --today YYYY-MM-DD`.
4. Regenerate docs: `hotam gen-spec --domain <path>`.
5. Verify: `hotam all-violations --domain <path>` -- exit code 1 means at least one structural invariant broke; fix before committing.

### Test layers

- Iterate with the fast layer: `go test -short ./...` (or `make test-fast`).
  Slow tests (full-domain renders, compile-cache builds, `go build`/`go test`
  subprocesses, e2e) skip themselves under `-short` via a `testing.Short()`
  gate with an explicit reason — copy that idiom for any new slow test so the
  fast layer stays fast.
- Inside a sprint run only what the change can reach: `make test-affected`
  (packages changed since `BASE`, default `origin/master`, plus everything that
  imports them and the packages that read the real domains when `domains/`,
  `docs/` or the crystals changed; `SHORT=1` adds `-short`). Each task closes
  with its affected run; the FULL suite runs once, at the end of the sprint.
- Before pushing, run the full suite: `make check` (build + gofmt + vet +
  `go test -race -timeout 30m ./...`). Full mode runs every test; `-short`
  changes nothing there.
- The universality corpus (`cmd/hotam/testdata/corpus/`, run by
  `TestExternal_UniversalityCorpus`) is the guard for "once a requirement could
  be written down, it stays writable": foreign domains and hard forms of
  requirement walk the whole consumer pipeline. A new obligation, a tighter
  check or a new flag is accepted only if the corpus stays green without editing
  its domains; a domain that would have to change is a regression in
  universality, not a fixture to update. A form that becomes writable joins the
  corpus as a new domain.

Compile artifacts belong to the process that created `hotam-compile-*`, not to
a persistent cross-process cache. CLI command handlers must return errors/status
and use `parseCommandFlags`; only the outer `main` calls `os.Exit`, after cleanup.
Test packages that can execute gate compilation must call
`gate.CleanupCompileCache()` after `m.Run` in `TestMain`, check its error, then
exit. Cleanup requires all cache users to have stopped. A failed deletion keeps
the owned path for another cleanup call and must not be ignored. Abrupt process
termination cannot run cleanup; never delete another process's directories by
wildcard while repairing an orphan.

### Code style

- **Go**: formatted with `gofmt` (or `go fmt ./...`); keep `go vet ./...` clean.
- **Line endings**: LF (enforced by `.gitattributes`).
- **Encoding**: UTF-8 everywhere.
- **No version bumps** without maintainer approval.

### Adding a requirement

Use `hotam apply-proposal` with a `ProposedRequirement` JSON:

```json
{
  "kind": "Requirement",
  "id": "R-your-requirement",
  "claim": "One atomic claim (no semicolons, no 'and + verb').",
  "owner": "your-stakeholder-id",
  "status": "DRAFT",
  "why": "Why this requirement matters.",
  "assumptions": ["A-relevant-assumption"],
  "enforcement": "STRUCTURAL",
  "enforced_by": []
}
```

Apply it with:

```bash
hotam apply-proposal your-proposal.json --domain domains/hotam-spec-self --today 2026-07-12
```

See `docs/PROPOSAL-REFERENCE.md` for the full set of proposal shapes (conflicts, rejections, entity types, etc.).

### Review freshness policy

Every SETTLED requirement carries `last_reviewed_at` / `review_after` so `hotam due` can tell OVERDUE from NEVER-REVIEWED instead of reporting on empty fields. Default policy: a requirement is due for re-review 6 months after it was last confirmed. When you settle a requirement (via `ProposedRequirement` or a `ProposedConflictTransition` that settles it), set `last_reviewed_at` to the settlement date and `review_after` to that date + 6 months; re-affirming an existing SETTLED requirement without changing its content is a `ProposedReviewMark` proposal (`kind: "ReviewMark"`, fields `requirement_id` / `reviewed_at` / `review_after` / `evidence`), applied the same way as any other proposal; `evidence` is mandatory and must carry at least one non-whitespace entry (a mark with no attestation is indistinguishable from an administrative date backfill — see R-review-mark-carries-evidence). TODO: auto-defaulting `review_after` to `settled_at` + 6 months inside `ProposedRequirement`'s mutate step (so authors don't have to compute it by hand) is deferred -- it changes behavior for every future `Requirement` proposal, not just the backfill, so it needs its own resolver-approved change rather than riding along with a one-time backfill.

## Pull request guidelines

- **One concern per PR** -- atomic changes are easier to review.
- **Tests required** -- new functionality must have tests (`go test ./...`); existing tests must stay green.
- **Docs auto-generated** -- run `hotam gen-spec` and commit the output; drift between the graph and generated docs is a defect.
- **No silent conflict closure** -- the AI presents, the human resolver decides.
- **Green gate before commit** -- `go test ./...` and `go vet ./...` must pass before you commit; `go test -race ./...` is required for anything touching concurrency.
- **Quick local checks** -- a `Makefile` mirrors the CI gate: `make build`, `make vet`, `make test-race`, `make fmt-check`, and `make check` (runs the whole set). `make gen` regenerates the main domain docs. Run `make check` before pushing to catch CI failures locally.

## Code of conduct

Be respectful, constructive, and honest. We value clarity over cleverness.

## License

By contributing, you agree that your contributions will be dual-licensed under MIT OR Apache-2.0.
