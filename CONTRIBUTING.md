# Contributing to HotamSpec

Thank you for your interest in contributing!

## How to contribute

1. **Fork the repository** and create your branch from `master`.
2. **Build the CLI**: `go build -o bin/hotam ./cmd/hotam` (or `go run ./cmd/hotam <command>` without building).
3. **Make your changes** -- follow the patterns below.
4. **Check before pushing**: `gofmt` and `go vet ./...`. CI runs the full suite on every pull request, `-race` included; run it locally only if you want the answer sooner.
5. **Regenerate docs**: `go run ./cmd/hotam gen-spec --domain <path>` -- commit the regenerated files.
6. **Open a Pull Request** with a clear description.

## Development workflow

### The closed loop

**`graph.json` is never edited by hand**: a write is refused when it does not match `graph.lock`.

1. `hotam what-now --domain <path>` -- the top-priority action.
2. Make the change where it belongs. The framework's own requirements are Go code, see
   [Adding a requirement](#adding-a-requirement). Everything else is a JSON proposal, see `docs/PROPOSAL-REFERENCE.md`.
3. Write it: `hotam sync-self` for requirements, `hotam land proposal.json --domain <path> --today YYYY-MM-DD` for a
   proposal. Both regenerate the documents and check the graph.
4. `hotam all-violations --domain <path>` -- exit code 1 means at least one structural invariant broke; fix before committing.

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
  with its affected run; the FULL suite runs in CI on the pull request.
- To run the full suite yourself: `make check` (build + gofmt + vet +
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
`gate.CloseExecutionSessions()` after `m.Run` in `TestMain`, check its error, then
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

The framework's own requirements (`domains/hotam-spec-self`) are Go code: `hotam apply-proposal` and
`hotam land` refuse Requirement and Rejection proposals there. Register the requirement in
`internal/selfspec/requirements_<topic>.go`:

<!-- contributing:selfspec-requirement -->
```go
var _ = Requirements.MustRegister("R-your-requirement", ontology.Requirement{
	ID: "R-your-requirement",
	ClaimTexts: ontology.LocalizedText{
		"en": "One atomic claim.",
		"ru": "Одно атомарное утверждение.",
	},
	Owner:       "framework-author",
	Status:      "DRAFT",
	Why:         "Why this requirement matters.",
	Enforcement: "PROSE",
})
```

The self specification reads in English and Russian, so a new claim, atom phrase or scenario step comes with both; reasons
stay in English.

Then project it onto the graph. The first command is a dry run that prints the diff and its hash; show
the diff to the resolver, and write only after approval:

```bash
hotam sync-self --domain domains/hotam-spec-self
hotam sync-self --domain domains/hotam-spec-self --today <YYYY-MM-DD> --confirm-hash <hex>
```

Without a local Go toolchain, or to leave the work to a machine: `gh workflow run regen.yml --ref <branch>` syncs and
regenerates on GitHub and leaves the result as the artifact `regen-patch`.

`gen-spec` does not add requirements by itself: it refuses while the code is ahead of the graph and names the command to
run, as it does for a consumer.

When the requirement is an atom, its entry says only what the code does not: `ID`, `Topic`, `Why`, the dates, `EnforcedBy`,
real `Assumptions`, `Relations` and `SourceRefs`, and the method in `ImplementedBy`. The text, the test, the order and the
values of `atom_defaults` are derived; an entry that repeats them fails a test.

CI compares every pull request with its base: a requirement that executed code described (an atom, a recorded story or
examples) and no longer does is named. A loss on purpose is accepted when the pull request itself adds a line to
`CHANGELOG.md` for it: ``- No longer described by executed code: `R-example` — the reason.`` An older mention does not count.

Before writing a claim by hand, ask what kind of rule it is:

- A rule one object can answer about itself ("a conflict stands between at least two different requirements") is an
  **atom**: a method whose doc comment is the claim, and a test that shows it on examples, the "no" case included. Rules
  of a well-formed graph live in `internal/rules`; give the object only the fields the rule needs. The text, the links
  and the id come from the code. An entry in the registry is needed only for its `Why`, or to keep an older id.
- When such a rule must hold for every node of a graph, a `check_*` in `internal/invariants` walks the nodes and calls
  the method. It never repeats the condition.
- A rule about the whole graph at once or about files on disk is an **invariant** alone: a `check_*` with a hand-written
  claim that promises no more than the check proves.
- Several steps in order (a write that rolls back, a sync) are a **scenario**: `NewScenario` in the test of the operation.
- A rule of human or agent conduct is **prose**: `INHERENTLY_PROSE`, never ENFORCED.

One decision is one atom: when the code reports the parts of a rule separately, write an atom for each. Do not write a
method only to have an atom. The full table is in
[AUTHORED-SPEC-CONTRACT.md](docs/AUTHORED-SPEC-CONTRACT.md), section 14.

Everything else (conflicts, assumptions, review marks, entity types) stays a `Proposed*` JSON landed
with `hotam land <file.json> --domain <path> --today <YYYY-MM-DD>`; see
`docs/PROPOSAL-REFERENCE.md` for the shapes.

### Review freshness policy

Every SETTLED requirement carries `last_reviewed_at` / `review_after` so `hotam due` can tell OVERDUE from NEVER-REVIEWED instead of reporting on empty fields. Default policy: a requirement is due for re-review 6 months after it was last confirmed. When a requirement is settled, record `last_reviewed_at` (the settlement date) and `review_after` (that date + 6 months) with a `ReviewMark` proposal; re-affirming an existing SETTLED requirement without changing its content is a `ProposedReviewMark` proposal (`kind: "ReviewMark"`, fields `requirement_id` / `reviewed_at` / `review_after` / `evidence`), applied the same way as any other proposal; `evidence` is mandatory and must carry at least one non-whitespace entry (a mark with no attestation is indistinguishable from an administrative date backfill — see R-review-mark-carries-evidence). This repository declares `"review_skips_guarded": true` in its manifest: an ENFORCED requirement and one with `blocked_on` are GUARDED and need no calendar review (R-review-calendar-skips-guarded).

## Pull request guidelines

- **One concern per PR** -- atomic changes are easier to review.
- **Tests required** -- new functionality must have tests (`go test ./...`); existing tests must stay green.
- **Docs auto-generated** -- run `hotam gen-spec` and commit the output; drift between the graph and generated docs is a defect.
- **No silent conflict closure** -- the AI presents, the human resolver decides.
- **Green gate before merge** -- every CI job must pass on the pull request before it is merged (R-tiered-gate-not-a-commit-gate).
- **Quick local checks** -- a `Makefile` mirrors the CI gate: `make build`, `make vet`, `make test-race`, `make fmt-check`, and `make check` (runs the whole set). `make gen` regenerates the main domain docs. None of it is required before a push: CI is the gate.

## Code of conduct

Be respectful, constructive, and honest. We value clarity over cleverness.

## License

By contributing, you agree that your contributions will be dual-licensed under MIT OR Apache-2.0.
