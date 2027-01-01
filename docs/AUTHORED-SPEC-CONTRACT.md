# AUTHORED-SPEC-CONTRACT.md — the authored executable specification contract

Status: in force, **version 2** (version 1 plus the scenario-generated spec). Version 1, the contract of the authored
links `implemented_by`/`verified_by`, is §1–§7; the scenario layer is §8; self-executing atoms are §9.
Replaces the withdrawn code-generation contract (`gen-code`; the text is in git, the reasons are in "History" below).
Scope: the rules by which HotamSpec is a discipline for building and checking an **authored executable specification**,
not a code generator. An agent who has understood the domain writes the code spec (models → fields → methods →
scenario tests that generate the normative text) **by hand**; the engine holds the structural floor and generates only
derived documentation projections.

## 0. The inversion in one sentence

HotamSpec is **not a code generator** but a **discipline for building and checking an authored executable
specification**. The framework does not write the model for the agent: it **makes the agent leave a checkable result**
(real links, real tests) and generates only **derived projections** (`REQUIREMENTS.md`, `MODELS.md`,
`TRACEABILITY.md`, `COVERAGE.md`, `UNENFORCED.md`), never the code itself.

HotamSpec itself is built the same way, with a DECLARED asymmetry. Its engine code (`internal/ontology`,
`internal/proposal`, ...) is authored by hand; the domain `hotam-spec-self` links the engine's requirements to that code
and keeps a STRUCTURAL floor over itself (real symbols, tests and links, `check_self_requirements_match_registry`). But
the domain does NOT declare `discipline: "full"` in its `manifest.json`, so it has not opted in to the FULL
scenario-generated spec it asks of consumer domains (`check_settled_requires_scenario` and its neighbours are honest
no-ops without the opt-in). This is a conscious debt, not a hidden exception; how many SETTLED requirements have no
carrier is shown by `domains/hotam-spec-self/docs/gen/COVERAGE.md`. Paying it means giving those requirements a carrier
and migrating them to scenarios, not flipping the flag.

## 1. The authored `spec/` layer

```
domains/<d>/
  manifest.json            # purpose/goals/director (authored, hand-edited)
  graph.json               # requirements/axes/processes/conflicts (through the mediation loop)
  spec/                     # the AUTHORED code spec — written BY HAND, the engine never overwrites it
    model/                 # object model: aggregates, value objects, fields, invariants
    application/           # operations/scenarios (business actions)
    policy/                # policies/gates/predicates
    tests/                 # substantive executable tests (or beside the code, the Go idiom)
    go.mod
  docs/gen/                # GENERATED projections (the engine overwrites them)
    REQUIREMENTS.md MODELS.md TRACEABILITY.md UNENFORCED.md COVERAGE.md PIPELINE.md
```

The key difference: `spec/` is **authored and never overwritten** by the engine, except for the files it put there itself:
`spec/hotamspec/`, `spec/hotamontology/` and a `spec/registrydump/main.go` with the generator's banner. `docs/gen/` is
**derived and always safe to overwrite**. By default tests sit BESIDE the code (`spec/model/risk_test.go` next to `spec/model/risk.go`; by
the Go idiom a same-package test sees unexported constructors and invariants); `spec/tests/` is for scenarios that cross
models. The resolver does not care about the layout: `verified_by` carries an explicit path.

For HotamSpec as a self-hosting domain (`hotam-spec-self`) the "authored spec/" is the engine itself (`internal/`,
`cmd/`) relative to the repository root, where `go.mod` lies, not a `spec/` directory inside
`domains/hotam-spec-self/` (for how the root is resolved see §5).

## 2. The link schema: requirement → code → test

Every requirement carries two ORTHOGONAL optional fields (`internal/ontology/requirement.go`,
`ImplementedBy`/`VerifiedBy`):

```json
{
  "id": "R-risk-owner-required",
  "enforcement": "ENFORCED",
  "implemented_by": ["spec/model/risk.go:NewRisk"],
  "verified_by":    ["spec/model/risk_test.go:TestNewRisk_RejectsMissingOwner"]
}
```

- **`implemented_by`** — where the requirement is EMBODIED: a path-qualified `file:symbol` link to authored code (a
  function, method or type). It answers "WHERE is this implemented".
- **`verified_by`** — where the requirement is PROVEN: a path-qualified `file:test` link to a runnable
  `func TestXxx(t *testing.T)`. It answers "WHERE is this proven".

They are two mechanisms, never merged into one field and never aliases of each other (R-spec-link-embodied-vs-proven).
A symbol that embodies a requirement without a test that proves it, or the reverse, is an incomplete link: on the
authored path `ENFORCED` needs BOTH halves (R-enforced-requires-enforcer-or-authored-link).

`verified_by` is not a new name for `enforced_by`. `enforced_by` stays a separate field for the engine mechanism: bare
identifiers, where `check_x` resolves through the invariant registry `invariants.All.Get` and `TestY` through the
repository-wide AST scan `gate.TestFuncNames` over `internal/` and `cmd/`. `implemented_by`/`verified_by` are
path-qualified links resolved by parsing the ONE named file in the domain's `spec/` (or, for a self-hosting domain, in
the engine repository, see §5). Two fields, not two names of one thing.

### The `implemented_by` format

`<path>:<symbol>` — a path relative to the domain (or to the engine root for self-hosting), then the name of a
top-level function, a method (`Type.Method` names the receiver explicitly; a bare name matches any receiver) or a type.
Examples: `spec/model/risk.go:NewRisk`, `internal/ontology/lifecycle.go:Lifecycle`.

### The `verified_by` format

`<path>:<TestName>` — a path, then the name of a real `func TestXxx(t *testing.T)`. The name MUST start with `Test`.
Example: `spec/model/risk_test.go:TestNewRisk_RejectsMissingOwner`.

## 3. The readiness gate

A requirement **may be SETTLED without code**: that is honest roadmap debt, a recorded intention, not a hidden gap.
Moving to **`ENFORCED` needs real carriers**: EITHER the engine mechanism (`enforced_by` is not empty) OR the authored
mechanism (`implemented_by` AND `verified_by` are both not empty). The gate is a disjunction: neither path is required
by itself, at least one is (`check_enforced_requires_enforcer_or_authored_link`,
R-enforced-requires-enforcer-or-authored-link). There is no `ENFORCED` without a carrier.

### 3.1 The domain manifest: the `profile` field

Every manifest key is listed in [MANIFEST-REFERENCE.md](MANIFEST-REFERENCE.md). A domain manifest (`manifest.json`) may
carry an optional `"profile"`, a named profile that expands into a set of
manifest flags on load (`internal/loader`). One profile One profile is known now: `"atoms"` — `discipline: "full"`,
`requirements_authority: "code"`, `self_executing_atoms: true`, `gen_profile: "consumer"`. The rules: a profile expands
in one place, on load; a flag set explicitly in the manifest always wins over the profile's value; an unknown profile
name is a load error. Domains without `profile` load unchanged. The profile does not set `conformance.rule_cases`: that
one is needed only for `WithCase` semantics, not for discovering `Fact`/`Holds` methods.

## 4. Layered progression of coverage (general → specific)

Authored `spec/` coverage proceeds in layers, by the same principle as founding a domain
(R-authored-spec-layer-progression, refines R-domain-founded-in-wave-order):

1. **Models** — first ALL models of the domain (the whole skeleton of the object model: which aggregates, entities and
   value objects exist) before any one of them is detailed.
2. **Fields** — then the fields of each model.
3. **Methods** — then operations/methods: ALL interactions of the models (behavior, invariants, errors), not just one
   model's.
4. **Tests** — then substantive executable tests that prove the requirements against that code.

An agent does NOT take one requirement all the way from model to test before starting the next; it completes EACH layer
across the whole domain before moving to the next one. `COVERAGE.md` (§7) shows which layer the domain is at.

## 5. Catalogue of mechanical checks (the structural floor)

The engine checks six things MECHANICALLY (`internal/invariants/authored_links.go`,
R-authored-spec-links-mechanically-checked):

1. **`check_implemented_by_symbol_resolvable`** — every non-empty `implemented_by` entry parses as `file:symbol`, and
   the symbol (function, method or type) is really declared in the named file.
2. **`check_verified_by_test_resolvable`** — every non-empty `verified_by` entry parses as `file:test`, the name starts
   with `Test`, and it is a real `func TestXxx(t *testing.T)` in the named file.
3. **`check_verified_by_test_has_teeth`** — a resolved `verified_by` test is NOT empty and does NOT consist only of
   `t.Log`/`t.Logf`: it has a real assertion (`t.Error*`/`t.Fatal*`/`require.*`/`assert.*`) or a branch
   (`if`/`for`/`switch`/`range`).
4. **`check_verified_by_test_no_skip`** — a resolved `verified_by` test has NO unconditional top-level
   `t.Skip`/`t.Skipf` (a conditional skip inside a runtime check is a normal Go idiom and is not flagged).
5. **`check_verified_by_no_unrelated_reuse`** — reports one `verified_by` entry cited by two or more requirements that
   are not linked through `Relations` (`refines`/`depends_on`/`replaces`): one test cannot honestly prove unrelated
   claims.
6. **`check_enforced_requires_enforcer_or_authored_link`** — every `SETTLED`+`ENFORCED` requirement has a real carrier
   through the engine OR the authored path (§3).

The first five are NO-OPs for a requirement with empty `implemented_by`/`verified_by` (both fields are optional).

The resolver (`internal/gate/spec_resolver.go`, `ResolveSpecSymbol`/`ResolveSpecTest`) parses the ONE named file, never
the whole repository, because every entry carries its own path. The root is `gate.SpecRootForGraph(g)`: `g.DomainDir`
for an ordinary domain, or the engine repository root (found by walking up to the nearest `go.mod`) for a self-hosting
one (`g.SelfHosting`).

**Staleness**: a change of the authored model that orphans a link (`spec/...:Symbol` no longer exists) is found by the
same `check_implemented_by_symbol_resolvable`/`check_verified_by_test_resolvable` on the next run: the link becomes false
the moment the code changes, whatever the requirement's status.

## 6. The honesty boundary: structural floor vs mirror audit

The engine holds the STRUCTURAL floor: the cited symbol or test exists, resolves by name in the domain's authored
`spec/` tree, is not empty (has teeth), has no unconditional skip, is not reused between unrelated requirements and was
not orphaned by a code edit (R-structural-floor-vs-mirror-audit).

The engine **CANNOT** prove mechanically that a test *semantically* proves the requirement. That stays a **mirror
audit**: a human or an LLM reads the pair "requirement text ↔ authored code and test" WITHOUT guessing and WITHOUT
lexical or semantic heuristics built into the engine. The discipline:

- The engine guarantees "the code and the test are real and linked".
- The mirror audit certifies "they are really about THIS requirement".

Structural checks are NEVER presented as, or relied on as, a replacement for the mirror audit; its semantic judgement is
NEVER encoded as a lexical or keyword heuristic inside the graph's invariant layer (`internal/invariants`). The
temptation to fold semantic certification into the engine as "one more check_*" is exactly the failure this requirement
stands against.

## 7. Generated projections (instead of code)

Every document that describes a domain's authored `spec/` tree is a GENERATED projection, built by `hotam gen-spec` from
the graph and the `spec/` resolver, and is NEVER written or edited by hand (R-authored-spec-projections-are-derived):

- **`REQUIREMENTS.md`** — the requirement roster.
- **`MODELS.md`** — an overview of the authored models: structs, fields, methods, invariants, extracted from
  `spec/model` through `go/ast` (`internal/generator/models.go`, `BuildModels`).
- **`TRACEABILITY.md`** — requirement → `implemented_by` (file:symbol) → `verified_by` (file:test)
  (`internal/generator/traceability.go`, `BuildTraceability`).
- **`COVERAGE.md`** — which `SETTLED` requirements have real carriers (authored `implemented_by`+`verified_by`, resolved
  again by the resolver `TRACEABILITY.md` uses, or the engine's `enforced_by`), against honest roadmap debt and permanent
  discipline (`INHERENTLY_PROSE`), and which layer (models/fields/methods/tests, §4) the domain is at; the layer comes
  from the same `go/ast` scan as `MODELS.md` (`internal/generator/coverage.go`, `BuildCoverage`).
- **`UNENFORCED.md`** — the burn-down of the engine's `enforced_by` debt; authored coverage is read in `COVERAGE.md`.
- **`SPEC.md`** — the normative TEXT of the spec: under each requirement, its claim (from the graph) and the
  Given/When/Then/Value narrative of a REAL run of its `verified_by` test, recorded by the `hotamspec` recorder (§8). It
  is the only projection that needs tests to be executed (`hotam gen-spec --spec`, opt-in per run); its staleness is
  enforced by `check_spec_md_current` (§8.3). It is never written by hand.

`spec/` is the only artifact in this pipeline authored by hand and NEVER overwritten by the engine (apart from its own
vendored and generated files there); `docs/gen/` is the
generated side, ALWAYS safe to regenerate.

## 8. The scenario layer: `hotamspec` → generated SPEC.md and its gates

A test of the authored spec does DOUBLE duty: (1) it asserts behavior through calls of real methods (as in §2–§5), and
(2) it is the SOURCE of the spec's normative text. The text is a derived projection, never the original.

### 8.1 The `hotamspec` recorder

The recorder's canonical source lives in the engine (`internal/recorder/canon/hotamspec.go`) and is VENDORED into a
consumer domain as the one-file package `<domainDir>/spec/hotamspec/hotamspec.go` by `hotam vendor-recorder`, without a
cross-module `replace`. The invariant `check_recorder_current` compares the vendored copy with the canon by sha256
(after stripping the banner) and flags drift.

The API:

```
s := hotamspec.NewScenario(t, "R-package-integrity-zero-blockers", "package sign-off requires zero blockers")
s.Given("a package with one outstanding blocker", "rule_id", "ac-orphan")
s.When("SignOff is called")
s.Then("sign-off is rejected with ErrHasBlockers", errors.Is(err, ErrHasBlockers))
s.Eq("blocker_count is", p.BlockerCount(), 1)
s.Value("blocker_count", p.BlockerCount())
```

Choose between `Then` and `Eq` by the nature of the fact. `Eq(label, got, want)` is for facts that are VALUES
("blocker_count is 1"): it asserts equality through the canonical `renderValue` of both sides and records a `StepThen`
whose desc is `label + " " + renderValue(got)`, so the value in the text comes from the EXECUTION and not from the
author's hand (the text cannot say "born 1990" while the code asserts 1987); on a mismatch it calls `t.Errorf`
(non-fatal, like `Then`) and names the label, got and want. `Then(desc, cond)` is for boolean predicates ("sign-off is
rejected"), which have no value in the text.

**Strictness of `Eq`.** After dereferencing non-nil pointers, `got` and `want` must have THE SAME dynamic type AND the
same canonical rendering: `Eq("x", 1, 1.0)` fails (int vs float64), and so do two different struct types that render
alike. A convenience for constants: an untyped constant has no type of its own at run time, so a `want` of a predeclared
default type (bool/int/int32/float64/string) is converted to the type of `got` when `got` is a basic kind of the same
family (bool; any int/uint; float32/float64; string) and the conversion is lossless (round-trip, no overflow or
truncation). So `Eq("year", BirthYear(1987), 1987)` and `Eq("kind", Kind("a"), "a")` pass; there is no conversion
between families (int ↔ float).

**The default `When`.** `hotamspec.NewScenario(t, id, title, hotamspec.WithWhen("initialization"))` removes the repeated
`s.When(...)` from every scenario of a file. If the test has not called `When` before the first `Then`/`Eq`/`Value`, the
recorder inserts `StepWhen(desc)` right before it, so the steps (and SPEC.md) are identical to an explicit
`s.When(desc)` at that point. An explicit `When` always wins (there is no duplicate); without the option nothing changes.

**Teeth of `Then`/`Eq` (the detector).** Calls of `.Then`/`.Eq` count as assertions (teeth) ONLY if the test file
imports a package whose path is `hotamspec` or ends in `/hotamspec` (under any alias except `_`); `.Then(...)` on an
unrelated type in a file without the recorder is not teeth. The other rules (`t.Error*`/`Fatal*`/`Fail*`,
`require.*`/`assert.*`) are unchanged.

An ordinary `go test` is PLAIN ASSERTIONS: `Then` calls `t.Errorf` exactly like a hand-written test, and NO artifact is
written. Record mode is switched on ONLY by the engine, through the environment variable `HOTAM_RECORD_DIR`
(`hotamspec.RecordDirEnv`) set during `hotam gen-spec --spec`; then every `Scenario` serializes its recorded steps into
a canonical JSON artifact (`{req_id, test, title, steps[{kind, desc, values}], verdict}`). Determinism: key-value pairs
are kept in an ordered slice (not a map), values are rendered canonically (a float through `strconv.FormatFloat` 'g' -1,
a pointer is dereferenced and never printed as an address, an error through `.Error()`), and the artifact holds no
wall-clock time and nothing random.

### 8.2 Legacy one-language `SPEC.md` — scenario-generated narrative

This subsection describes the existing one-language `NewScenario` path.
Multilingual atom views and explicit rule/case rendering are specified in §13.
For this legacy path, `hotam gen-spec --spec` executes each `verified_by` test
through `go test` (`gate.RunVerifiedByTestRecording`) and builds the scenario
narrative with `gate.BuildSpec` / `BuildSpecFromRows`. By default, `gen-spec`
does not write this `SPEC.md`; generation is opt-in per run. Under each
requirement the narrative combines the graph claim with the real recorded
Given/When/Then/Value steps.

The `docs/gen/` files are mechanically regenerated, not hand-edited, but their
ordinary normative prose is authored `Claim`/`Why`/`Context` projected from
the graph. Only their structure (tables, IDs, statuses, links and counters) is
generated. In this legacy path, `SPEC.md` is the projection augmented by
machine-recorded scenario steps; it is a derived view, never the source of truth.

### 8.2.1 The requirements-as-code path: digitizing instead of prose

On the `requirements_authority: code` path there is no prose or verbatim original. The owner's statement is digitized
whole: atoms and methods of the model (the values and the relations between them, not pairs of scattered values) plus
the scenarios that produce the text. The generated sentence is the only text; it mirrors the code (`Eq` for values,
`Then` for predicates, `WithWhen` instead of a repeated `When`) and adds no fact beyond the owner's words. What was lost
or collapsed while digitizing is added back as code, and a replaced or withdrawn fact goes to `REJECTED` with `replaces`
(the graph is append-only). `Signoff.verbatim` is not used on this path.

### 8.3 Scenario-proof and freshness gates — independent triggers

Four invariants govern the legacy scenario-generated path. The scenario/model
obligations use the domain's explicit `discipline: "full"` trigger;
`check_spec_md_current` instead owns freshness when the legacy `SPEC.md` is
present. No check borrows a different check's trigger.

- **`check_settled_requires_scenario`** — in a `discipline: full`
  domain, each SETTLED requirement without an engine `enforced_by` carrier
  must have `implemented_by`, `verified_by` and at least one scenario-narrated
  test. Without `discipline: full` this obligation is a no-op. A requirement
  that names what blocks it in `blocked_on` is exempt and listed in `COVERAGE.md`.
- **`check_scenario_executes_impl`** — coverage proof: the engine runs the `verified_by` test with `-coverprofile` and
  checks that the lines of the `implemented_by` symbol were executed by THIS test (more than zero covered statements).
  This closes the main way to forge an artifact: a test that never calls the real methods.
- **`check_spec_md_current`** — a stale SPEC.md (the file on disk differs from what regeneration would give from the
  current graph and scenarios) is a violation, like the byte-identical gates of `gen-spec`. A NO-OP while no SPEC.md is
  committed at all ("the scenario layer is not connected yet"), the same contract as `check_recorder_current`.
- **`check_model_complete`** — layered completeness as a FINISHED STATE, not an order in time: a model bound to the
  discipline has documented fields, linked methods and scenarios. The gate does not see commit history; it checks the
  final completeness.

The honesty boundary (§6) holds to the letter: the engine holds the structural floor (real calls, coverage proof,
byte-identical SPEC.md), the mirror audit certifies semantic adequacy, and semantic judgement is NEVER encoded as a
lexical or keyword heuristic inside `internal/invariants`. Moving a domain to `discipline: full` is a ratchet: what
remains "inherently prose" is visible in `COVERAGE.md`, not hidden by a silent exception.

## 9. Self-executing atoms

A domain switches the mode on explicitly: `"self_executing_atoms": true` in `manifest.json`. The scenario mode of other
domains does not change; `NewScenario` stays for multi-step scenarios.

An atom is a named method without arguments. A value method holds one `return` with one expression. Its phrase is the
first line of the doc comment; a method heading such as `BirthYear —` is not part of the phrase. The requirement's text
is derived from the phrase and the value actually executed: "Year of birth — 1987.".

This section describes the legacy one-language Fact mode; language blocks and the rule/case mode are described in §13.

```go
// year of birth
func (h Person) BirthYear() BirthYear { return h.born }

func TestBirthYear(t *testing.T) {
    hotamspec.Fact(t, Init().BirthYear, BirthYear(1987))
}
```

`Fact` executes the method it was given once, checks the value and returns `Evidence`. Closures, anonymous functions and
free functions are not subjects. The artifact keeps the method's normalized `Subject` and the executed value; the `-fm`
suffix, a pointer receiver and the parameters of a generic type do not change the identity.

A relation is a separate `bool` method, checked through `Holds(t, predicate, evidence...)`. The evidence is the results
of `Fact`, not repeated executions of the methods. `true` is expected by default; a negative relation is checked with
`hotamspec.Expect(false)`, without an anonymous wrapper. Branches are allowed in a relation method.

The default ID is `R-<receiver-kebab>-<method-kebab>`; an explicit override in the registry is matched by the method in
`implemented_by`. The other links are derived: `implemented_by` is the union of the subjects, `verified_by` the test
that executed them. The manifest's `atom_defaults` sets owner, status, why, created_at and settled_at; the default owner
comes from director, the default status is SETTLED. The registry holds only REJECTED entries,
overrides and requirements no test can run (PROSE). An override says only what differs from the derived values: a field left
out, or an empty list, is no change. A rename
that derives a new ID needs one of two entries: an override that keeps the old ID and names the new method in
`implemented_by` (the rule is the same, its history and acceptances stay), or an explicit REJECTED for the old
requirement and `replaces` on the new one. `sync-domain` lists all lost requirements at once and prints both. A handwritten
heading that does not match does not replace the derived text; it is an error.

Packages of subdomains live in `spec/model/<sub>/`; the walk is recursive. The order of atoms is the authored narrative
of the tests, not the position of the method in the source: packages are walked in order, inside a package test files and
`TestXxx` functions go in source order, inside a test in the order of the `Fact`/`Holds` calls. A `Holds` relation
stands at the position of its own call, so `Fact` evidence nested in its arguments follows right after it. An atom
proven in several tests takes the earliest position; a manual `DeclOrder` is not needed. `docs/gen/SPEC.md` is an index
of the package pages `docs/gen/spec/<pkg>.md`. If the inline requirements of a consumer crystal exceed 6000 characters,
links to the packages with counters are printed instead of nothing.

A command compiles each package's tests once and runs them once; every check and document of that command reads the same
results. The next command runs them again: no verdict is cached on disk. The checks of the phrase,
atomicity and single subject are structural; semantic proof stays with the mirror audit (§6).

## History: leaving gen-code

An early version of this contract (`GEN-CODE-CONTRACT.md`, its full text is in git) described `hotam gen-code`, a
generator that produced Go models, lifecycle methods and tests FROM the domain graph. The resolver withdrew that
generation on 2026-07-16:

- **`t.Log("no structural atom")` in 10 of the 22 requirements of the pilot domain** — under generation this was an
  honest note, "the generator cannot invent a structure", but an always-green test only looked like an executable
  requirement and covered nothing.
- **A lexical match is not meaning** — the generator guessed the structure from the words of the claim; the right way is
  to author it, not to guess.
- **`internal/generator/gocode` was removed together with the `gen-code` command** — keeping it as an optional bootstrap
  prototype was rejected: while `gen-code` lives there is a Trojan path of trust, where a revived directory of
  always-green `t.Log` stubs would be taken by a resolver for real enforcers. `testFuncRoots()` in `internal/gate` has
  no branch that trusts generated code.

The checking machinery (atom classifier, coverage audit, resolver) was not lost: it turned from "generate" to "verify
authored code" (§5–§6).

## 10. Operator questions → projections

The substrate (the graph and `gen-spec`) answers some classes of operator questions well and structurally cannot answer
others. The `docs/gen/*.md` files are mostly **memory for change** (confront/trace/status: "what does this break", "why
was this rejected before", "what is in debt now") rather than **memory for understanding** (overview: "how is the whole
thing built", its stages) — two different ways of working with the same graph.

| Question class | Example | Projection that answers |
|---|---|---|
| **orient** — "what matters now" | "what to do right now, what is the top priority" | Domain Map / manifest (`hotam what-now`, the DOMAIN-MAP block of CLAUDE.md) |
| **overview** — "how is the whole thing built" (stages/pipeline) | "what stages does this methodology have", "how does data flow from request to release" | `PIPELINE.md`, built from Process nodes, EntityType and the pipeline links between entities (R-domain-overview-projection) |
| **confront** — "what does this break or conflict with" | "does this idea conflict with what is accepted" | `REQUIREMENTS.md` (and `hotam confront`) |
| **trace** — "why was it rejected before" | "have we tried this already?" | `HISTORY.md` (anti-relitigation) |
| **status** — "what is in debt now" | "what is claimed but not guaranteed by code" | `what-now` / `UNENFORCED.md` |
| **authored coverage** — "which layer is the domain at, what is really proven" | "how many requirements have a real implemented_by+verified_by" | `COVERAGE.md` (§7), carriers and layer; `TRACEABILITY.md`/`MODELS.md` for detail by requirement and object |

An explicit rule: **if the substrate answers a class of questions WORSE than reading the original prose by hand, that is
a detectable defect of projection coverage, not an acceptable loss.** A new class of questions that no projection
answers is a reason to add a row to this table and, if the need is real, a SETTLED requirement modelled on
R-domain-overview-projection, not to leave the gap silently.

## 11. Code authority: requirements as Go code (`sync-domain`)

§1–§7 describe a domain whose requirements live in `graph.json` and get there through the mediation loop
(`hotam apply-proposal`/`land` over JSON proposals). The alternative: a domain declares
`"requirements_authority": "code"` in `manifest.json` and keeps its requirements as Go literals in its own
`spec/requirements.go` (through a mirror registry), with the graph as their projection.

How it works in a consumer domain (`hotam init-project` does steps 1–4 for you):

1. `<domain>/spec` is a Go module of its own:

<!-- contract:file spec/go.mod -->
```
module shop-spec

go 1.25
```

2. `hotam vendor-ontology --domain <path>` vendors a minimal mirror of `Requirement`, `Stakeholder` and `Registry` from
   `internal/ontology/canon` into `<domain>/spec/hotamontology/`.
3. The author writes requirements into a registry in `<domain>/spec/requirements.go`. It is a registry and not a slice:
   the bridge of step 4 calls its `All()`.

<!-- contract:file spec/requirements.go -->
```go
package spec

import "shop-spec/hotamontology"

var Requirements = hotamontology.New[hotamontology.Requirement]()

func init() {
	Requirements.MustRegister("R-refund-in-days", hotamontology.Requirement{
		ID: "R-refund-in-days", Claim: "A refund is paid within ten days.", Owner: "shop-owner", Status: "SETTLED",
		Why: "The law sets the term.", Enforcement: "PROSE", Enforceability: "INHERENTLY_PROSE",
		CreatedAt: "2026-01-01", SettledAt: "2026-01-01",
	})
}
```

   The owners the graph does not know yet stand beside them:

<!-- contract:file spec/stakeholders.go -->
```go
package spec

import "shop-spec/hotamontology"

var Stakeholders = hotamontology.New[hotamontology.Stakeholder]()

var _ = Stakeholders.MustRegister("shop-owner", hotamontology.Stakeholder{ID: "shop-owner", Name: "Owner", Domain: "shop"})
```

4. `hotam scaffold-registrydump --domain <path>` writes `<domain>/spec/registrydump/main.go`, which prints both registries.
   Run it again after adding or removing `Stakeholders`: the bridge names the registries it found. A bridge of your own,
   without the generator's banner, is left as it is; it prints `{"requirements": [...], "stakeholders": [...]}` or the array
   of requirements alone. In the object both lists are there, and an empty one is `[]`, not `null`.
5. `"requirements_authority": "code"` in `manifest.json` closes `apply-proposal`/`land` to hand-authored
   Requirement/Rejection proposals for that domain.
6. `hotam sync-domain --domain <path>` reads the Go registry (through `go run ./registrydump`), shows the difference by
   default and writes it with `--confirm-hash`, mirroring Go→graph with the same handshake and gate order as `sync-self`.

For this authorized code projection, the engine uses
`loader.LoadGraphForCodeProjection(path)`, gated to self-hosting or
`requirements_authority: "code"`. Ordinary `loader.LoadGraph` remains strict.
It retains strict wire, manifest and core-graph validation, deferring only
stale Requirement-conformance checks. After the source-to-graph projection,
callers must run `loader.ValidateGraph` before `loader.WriteGraph` persists it.

The self-hosting domain `hotam-spec-self` uses the same mechanics through `sync-self` (its Go registry is
`internal/selfspec/requirements_*.go`). The direction is ALWAYS Go→graph (the code is the original), never graph→Go: the
same "authored spec, not a code generator" principle.

## 12. Observations, findings and sources

`hotam evidence --domain <path> --write` executes checks and saves compact
`EVIDENCE.md` / `FINDINGS.md` views and linked requirement/case pages beneath
`docs/gen/evidence/`; configured languages have separate locale directories.
The full machine packet is optional: `--json` emits it, and `--json --write`
also saves shared `docs/gen/evidence.json`. Default publication removes only
recognized legacy automatic packets, not authored or unknown-schema JSON.
The findings CLI requires the explicit `--json --write` packet. The packet
records an input fingerprint, and the CLI reports it as `current`, `stale` or
`unknown` (no fingerprint). This reports
observations, not graph mutation or publication of a successful normative
SPEC. On discrepancy, files are still saved before nonzero exit. A passing
test remains visible when a sibling in the package fails. Atom-domain reports
also collect real `spec/model` artifacts before the first successful
`sync-domain`, when the graph may still be empty.

`Fact` records actual/expected. `WithInput(value)` and
`WithContext(ArtifactContext{Implementation, ImplementationVersion,
SpecVersion, Profile, Target, Operation, Producer, Components})` add explicit
input and caller-supplied context; versions and components are never guessed.
`Target`, `Operation` and `Producer` distinguish selection/provenance. The
runtime `Components` list is separately recorded from manifest compositions;
only values actually supplied by the producer are stored, in deterministic
order.

`Observed(value, Observe(name, input, actual, expected)...)` remains the
generic nested-summary API. `Bytes`, `Text`, `Integer`, `Float64Bits`,
`Scalar`, `Diagnostic`, `Object` and `Array` create exact typed payloads for raw
observations. The method runs once; `Fact` compares the underlying value and
preserves the nested comparisons. A failed nested comparison makes the real
`testing.T` fail even when its summary matches `want`.

Collections use explicit wire kinds: `{kind:"object", fields:{...}}` and
`{kind:"array", items:[...]}`. Object fields are domain data, including literal
`kind`, `entries`, `items` and `length` keys; none selects or unwraps a transport
representation. Ordered `items` preserve positions, and explicit `[]` and `{}`
remain distinct from absent payloads. Integers retain exact decimal strings;
binary64 values retain their bits, including signed zero and NaN payloads.
Reader JSON5 omits technical bit/offset diagnostics without changing evidence.
Malformed selected values reject publication. Valid non-UTF-8 byte values use
an explicit opaque-byte explanation and a link to exact evidence, never a
counterfeit `null` or string semantic value.

The `specification_sources` list in `manifest.json` holds objects
`{id, path, version, sha256}`. A relative path is counted from the domain, for
self-hosting from its Go module root. An absolute path is given explicitly.
`project://upstream/spec/...` resolves from the project of the given domain
through its existing project markers, whatever the CWD and the process
environment. An empty, absolute or drive/backslash path and a path leaving the
root are forbidden. The version is the author's declaration; the SHA-256 is
checked against the actual bytes. `Requirement.SourceLinks` holds
`{source_id, anchor}`; the anchor is an existing Markdown heading or a range
`Lx-Ly`/`Lx`. The check of existence and hash is structural: it does not prove
that a method semantically covers the clause. Old free-form `SourceRefs` do not
become confirmed sources.

The report distinguishes `verified`, `discrepancy`, `unsupported_recommendation`,
`unreachable` and `unverified`. The first two are computed from execution. An
authored `Coverage` declaration holds status/rationale/profile; unreachable
needs a rationale, a profile and source links, an unsupported recommendation a
rationale and source links. Such a declaration does not suppress a discrepancy
that was really observed. What was not executed or is unavailable is not
verified.

Finding preserves the norm, method, test, case, comparison, profile, target,
producer and component provenance with a content-addressed ID. Its initial
status is unreviewed: the framework does not decide whether the specification,
model or implementation is at fault. `hotam findings list|show|review` stores
separate human review in `docs/reviews/finding-reviews.json`. Review requires
kind (`specification_issue`, `model_issue`, `implementation_issue`,
`needs_review`), status (`open`, `resolved`), rationale and decision-ref. It
does not change observations or verdicts. Locale selection does not affect
finding identity or transfer a review; source/case changes follow the existing
fingerprint rules. This is not a verdict cache.

`confront` labels lexical overlaps as `lexical_suspicion`; shared
implementation/source links or Relations strengthen them to `linked_suspicion`
but do not establish a contradiction. A `formal_conflict` comes from an explicit
unresolved Conflict carrier that lists both requirements. Only such a carrier
blocks a write without a recorded decision; opposite-marker words alone do not
block and do not produce a false acknowledgement history.


## 13. Atomic multilingual and conformance specifications

This section extends the plain authored-spec path without replacing it. One
graph, requirement identity, source index, test snapshot, evidence store and
review store serve every language. Language views and multiple cases are not
separate requirement copies. Structural presence, case execution and corpus
pass do not establish semantic equivalence, exhaustive input coverage or
complete conformance.

### 13.1 Language and source-text contract

`manifest.json` may declare `languages`, `default_language` and
`conformance`. Their Go fields are `loader.DomainManifest.Languages`,
`DefaultLanguage` and `Conformance`. The resolved `Graph` carries
`Languages`, `DefaultLanguage`, `RenderLanguage` and `Conformance` as
invocation-local state; `RenderLanguage` is a view on the shared graph, not a
second graph.

- Without `languages`, the existing one-language mode and output names remain
  unchanged. A one-code list is also one-language mode; its default may be
  omitted or equal that sole code. Plain doc comments remain valid.
- A multi-language list must be non-empty, unique, path-safe, supported and
  paired with a `default_language` in the list. The current service catalog
  supports `en`, `ru` and `zh`. Unsupported or invalid codes are errors;
  generators do not choose an OS/terminal/doc-language guess.
- A fixed service-template key missing from a selected locale is a typed
  missing-translation error. There is no English fallback. Catalogs cover
  framework/tool descriptions and fixed rendering templates only; authored
  claims, history, review rationale, quotes, SDK output, code and identifiers
  remain authored or raw.

For multilingual atoms the sole comment syntax is `>>>>> lang=<code>` in the
method's Go doc comment. Each declared language has exactly one non-empty
block; malformed markers, text outside blocks, unknown/duplicate codes,
empty blocks or a missing declared language are errors with file/method/line/
language context. A plain unmarked phrase is not a multilingual fallback.

A scenario is worded in another language by `In` right after the title or the step it
translates:

```go
s := hotamspec.NewScenario(t, "R-order-paid", "An order is paid")
s.In("ru", "Заказ оплачен")
s.When("the customer pays")
s.In("ru", "покупатель платит")
s.Eq("cents charged", order.ChargedCents, 300)
s.In("ru", "списано центов") // the label only; the value comes from execution
```

A scenario that uses `In` for a language words its title and every step in it, or its test
fails and names what is missing. A scenario without `In` for a declared language is shown as
written, and `gen-spec` names the requirement in a note. The default step of `WithWhen` cannot
be worded; call `When` instead. Case ids, keys and recorded values are data and stay as they are.

Rule methods may follow their first, short claim paragraph with a detailed
normative body. SPEC preserves its paragraphs, Markdown tables and fenced
grammar; graph claims retain only the short phrase. A body line
`include: spec/model/text.go:ConstantName` includes that documented typed
constant's text for the same language from the invocation's parsed AST snapshot.
Shared constants use the same strict language blocks. Missing references or
translations fail closed; active nested includes are not supported. Backtick
and tilde fences retain their marker and opening length: only a matching,
sufficiently long delimiter closes a fence. `include:` inside fenced code is
literal Ktav, including in referenced constants. An unclosed fence keeps the
remainder literal through EOF. Includes resolve from the parsed AST, never
from a publication-time Markdown read or another test execution. Legacy views
link repeated paragraphs to their first definition; document-enabled domains
use the explicitly authored block identity. Non-executable context and
recommendations must be identified as such, not represented as passing checks.

`conformance.document_sections` opts into the authored reader document.
Each section declares stable `id`, optional `parent_id`, sibling `order`,
`title_texts` for every configured language and ordered `blocks`. A block has
its own stable `id`, a `text_ref` naming a documented typed Go constant,
`role` (`normative`, `informative`, `recommendation` or
`profile_qualification`), explicit `clause_ids`, optional `examples` and
localized `qualification_texts`. Each `DocumentExample` supplies `case_id` and
a nonempty ordered `comparison_names` list; selecting an entire runtime journal
is not supported. IDs and constant names describe meaning;
source line links remain provenance and never become identity.

The canonical SPEC follows that section tree and emits every shared block
once. Only explicitly selected, uniquely named comparisons supply additional
explaining examples. Their cases require relevant declared clause scope,
unqualified applicability and passing exact comparisons in the same snapshot.
Unselected diagnostics remain evidence-only. There is no first-N selection,
whole-journal promotion or silent omission.
Unknown/duplicate IDs, cycles, ambiguous order,
missing translations/text, conflicting case metadata and failed selected
comparisons reject the entire rendered bundle. Focused package shards link
back to the complete canonical document.

Source inputs containing CR/CRLF, tabs or other Unicode control characters
are presented as explained escaped JSON5 string notation, without normalizing
their original bytes. Ordinary source remains literal Ktav; every selected
example links to its exact case evidence.

`CaseDefinition.ClauseIDs` / `CaseContext.ClauseIDs` delimit the concrete
assertions witnessed by a case, separately from a method's broad `ClauseLinks`.
In document domains an absent scope supplies no clause proof; explicit `[]`
is evidence-only and survives transport/merging. A contradictory recorded
scope is rejected rather than broadened. Legacy non-document declarations
retain their existing structural inference. Evidence reports structural
decomposition separately from `WitnessCaseIDs`; only passing applicable,
unqualified executions contribute witnesses. An empty witness set is
`unproved`, not PASS. Corpus fixtures cannot individually witness a whole
corpus contract; a complete validated aggregate must declare that scope.

An `ExecutionSession` owns the invocation's content-keyed ASTs, compilation
and observed results. Package captures run declared test/case parents and
discovered atom tests once, with their union of implementation coverage;
unrelated tests are not part of that snapshot. Explicit full-package execution
still runs the complete package. Admitted tests require real terminal verdicts.
Independent sessions execute afresh, without a persistent/native Go PASS replay.
`Close` rejects new work, joins existing users and deletes only its own paths;
failed deletion retains ownership and reports retryable errors. An acquired
immutable snapshot renders without executing tests, even after its owner
closes. New execution/evidence requests require live ownership and invalidate
on content or profile changes, including edits preserving mtime and size.

Logical freshness ignores publication-output rewrites and calendar rollover.
The locale-independent publication-date marker supplies the date for comparing
the published projection; live review/overdue classifiers still use today.

Case detail pages retain an exact captured journal. Their versioned first-line
marker binds source, engine, declarations, locale/path, case/profile/producer
and terminal comparison proof; a separate SHA-256 checks the published body.
Independent passing executions may produce different temporary paths or raw
diagnostic wording without making that captured journal logically stale.
Source/profile/verdict/qualification changes, malformed metadata and damaged
body bytes remain stale. Only the first line is metadata; marker-looking user
data in the body stays literal. This is checksum integrity, not a signed attestation.
Normative SPEC and deterministic non-case views still require exact bytes.

Bool atom methods (`func (...) T bool` in fact/holds mode) may author a
negation phrase: a doc line after the main phrase starting with `not: ` (in
multilingual mode, its own `not: ...` line inside each language block, paired
with that block's phrase). A `not:` line is never part of the main phrase;
misplaced, empty or duplicate `not:` lines are errors. Claim rendering for
bool steps: value `true` renders the bare phrase (`Phrase.`); value `false`
renders the authored negation phrase (`Negation phrase.`); a `false` verdict
without a `not:` phrase for the language is an error — the wording is never
auto-generated. Non-bool value-facts keep the `Phrase — value.` form. For
`Holds`, the claim is only the predicate's phrase; evidence methods remain in
the artifact and SPEC observations, never concatenated into the claim.

Rendered values are localized the same way. In a multilingual domain, an
executed value that matches a typed string constant of the subject method's
return type is substituted with that constant's translation: the constant's
doc comment carries the same `>>>>> lang=<code>` blocks, and each projection
uses its own block text. Constant blocks follow the same strictness as
method phrases: unknown, duplicate, empty or missing declared languages are
errors with file/constant/line/language context. A matched string constant
without any language blocks is itself an error ("string constant value
without translation in a multilingual domain") — the English projection never
silently contains Russian values. Values that must not be translated mark
that intent with a single `>>>>> lang=*` block in the constant's doc; it must
be the only block, and the raw value renders verbatim in every language.
Numbers, bools (which keep their own `not:` semantics) and values with no
matching constant are unchanged; in one-language domains nothing of this
applies and constants need no blocks.

The source index retains each language's phrase and source position. One
`Requirement` keeps one ID, method/test links and relation graph. Its typed
`ClaimTexts` (`claim_texts`, `ontology.LocalizedText`) carries the derived
claim for every declared language. A rule claim is its authored doc norm; a
value-fact claim combines the doc phrase with the executed value. `Claim` is
mechanically the `default_language` entry, not a second manual translation or
fallback. In single-language payloads, absent localized fields stay absent. Editing a
non-default translation is preserved in source→graph diffs and confirmation
hashes. Switching only the render locale does not alter identity, verdict,
coverage or finding review; source edits still follow the content-addressed
identity rules.

REJECTED history is exempt from multilingual claim coverage: its wording is
historical, so `claim_texts` is optional for a REJECTED requirement in a
multilingual domain — a single historical formulation (`Claim` and/or a
`claim_texts` subset over the declared languages) is accepted without full
language coverage or a `Claim` exact match, and switching `default_language`
does not invalidate REJECTED history. Projections show the historical wording
as is for every locale, without substituting the default language and without
a missing-translation failure. For all other requirements, `sync-domain` /
`sync-self` derive an empty `Claim` from `claim_texts[default_language]`
before validation; if both are set and differ, that remains an error.

The default language keeps the names a one-language domain has: `docs/gen/SPEC.md`,
`docs/gen/spec/<pkg>.md`, `docs/gen/<NAME>.md`, `CLAUDE.md`. Every other language is
written beside it as `docs/gen/SPEC.<lang>.md`, `docs/gen/spec/<lang>/<pkg>.md`,
`docs/gen/<NAME>.<lang>.md` and `CLAUDE.<lang>.md`. So adding a language renames
nothing and breaks no link; `crystal_languages` limits which languages get a crystal. Changing `default_language` swaps the two sets. Under the
project-shared `framework/` only English is unsuffixed, whatever the default. A
package whose directory is named like a declared language is refused: its pages would
take that language's place. Rule/case roots contain all normative rules,
not just package indexes; shards remain focused locale-specific reading views.
Machine data (`graph.json`, optional `evidence.json`, review storage) is shared.
URI/code identifiers and shared machine-data files are never translated.

The output inventory is shared by rendering, freshness and cleanup. Every
view and shard is rendered before publication; a config/translation/render
error does not publish a partial new bundle. Existing recovery mechanisms
apply, but multi-file publication is not a filesystem-wide atomic snapshot.
On language add/remove, reverse transition or default change, only obsolete
generator-owned files are removed; authored files and durable review notes are
never cleanup targets.
`check_language_bundle_complete` owns source-language block completeness and
`check_language_outputs_current` owns localized-output freshness whenever a
language list is explicitly declared, including one code (where legacy
filenames remain unchanged). It compares generated localized docs and
language-aware boot crystals. It requires the full SPEC index/shard bundle in
multilingual mode; an explicit single locale follows the existing/legacy SPEC
promise. EVIDENCE/FINDINGS views and linked evidence pages are freshness-checked
when a report view is materialized or conformance auditing requires the bundle;
the optional full JSON packet is not a freshness prerequisite. The
legacy `check_spec_md_current` and `check_domain_claude_md_current` are no-ops
for explicit languages. This post-processing checker reuses the phase-one
violation/evidence snapshot, not a second source or test execution. Legacy
opt-ins do not activate either language obligation.

### 13.2 Rule atoms, cases and execution

`atom_kind` absent/empty preserves legacy fact mode; only an explicit `"rule"`
selects stable authored norm semantics. Neither a `bool` method nor a large
number of tests changes the kind implicitly. The ordinary `Fact`/`Holds`
contract continues to derive a value fact from phrase plus real value and
rejects conflicting values for one fact ID. In rule mode the authored doc
phrase is the stable norm; per-case values belong to case/evidence records and
never rewrite that norm.

`Requirement`'s optional JSON fields are `claim_texts`, `atom_kind`, `cases`,
`clause_links`, `strength`, `applicability` and `precedence` (all omitted when
empty).

`conformance.rule_cases: true` permits recorder rule/case mode; it is
independent of language configuration and older triggers, and does not enable
a scan of every model method. `self_executing_atoms` remains the explicit atom
discovery trigger. A domain using automatic `sync-domain` rule discovery must
declare both; neither one alone grants the other's behavior. `WithCase` on
`Fact` or `Holds` selects the authored-rule mode, retains the bound method's
requirement ID, and requires a non-empty case ID. Graph-aware processing
rejects the case mode when `rule_cases` is not enabled. Explicit graph
`CaseDefinition` declarations trigger their own conformance audit without
implicitly scanning methods. No new assertion DSL or per-case graph copy is
introduced.

`CaseContext` carries `ID`, `AtomIDs`, `Profile`, `Target`, `Operation`,
`Producer`, `Fixtures`, `Conditions`, `Sides` and `Selection`. It also accepts
optional runtime-only `Expected *TypedValue`, a shared oracle for a case that
compares multiple properties.

The persistent `CaseDefinition` includes typed `Input` and `Expected` as
independent case/oracle values plus selection metadata. Its file-qualified
`Test` link is derived from a real execution and addresses that case only; it
is not a `Requirement.VerifiedBy` alias and does not mark the atom verified.
Explicit graph/report cases may use a `CaseDefinition.Test` reference without
scanning model packages. Normal test-driven discovery projects `WithInput` and
the test's explicit `want`/`Expect` into a new case descriptor; these are
authored test data, never derived from SUT actual. A registry/proposal may
declare a case descriptor directly, but if so recorded declarations must
agree; discovery reports mismatch and does not overwrite explicit values.

The recorder `CaseContext` omits `Test` and `Input`: it obtains the test
identity from the real test/subtest and records `case_input` from the supplied
input. Its runtime `Expected` is omitted from the case object and deep-copied
only to the artifact's root `case_expected`; when absent, that root value comes
from `Fact`'s explicit `want` or `Holds`' `Expect`, never from actual output.
Each observation's `RawExpected` remains its own property-comparison
expectation, not the shared oracle. Runtime `case_input` / `case_expected` are
separate from the authored `CaseDefinition.Input` / `.Expected` metadata.

The pipeline associates the descriptor with the bound method's requirement
identity; optional `AtomIDs` allow one shared case to address additional
atoms. `Operation`, `Target` and `Producer` are explicit selection/provenance,
not inferred from a result. Reusing one case ID with conflicting metadata is
an error; compatible evidence can share one descriptor and one parse/
execution.
Explicitly compatible cases tied to the same file-qualified test justify
shared `verified_by` without inventing a `Relations` edge. Atom execution
checks reuse the invocation snapshot and require a passing recorded method
subject matching each implementation link; legacy scenarios retain their
test-specific coverage proof.


Cases can link several `AtomIDs`, while one atom can have many cases. Keep
independent conditions as separate atoms when each is independently
checkable. Case ID is stable across languages and actual results. Test,
input, expectation, profile, target, producer, fixture and composition changes
remain addressable in diff/fingerprint/evidence; they do not mint language
copies of the normative atom.

### 13.3 Source-clause inventory and corpus

`ConformanceConfig` has independent fields `RuleCases`, `Clauses`, `Profiles`
and `Compositions`. Rule recording is activated by `RuleCases`; clauses,
profiles and compositions bring only the checks for their own declared data.
Enabling `languages` does not make any of those inventories mandatory, and
legacy opt-ins do not activate them.

Each `SourceClause` has stable `ID`, `SourceLinks`, `Sides`, `Strength` and
optional `Applicability`. A `ClauseLink` on a requirement identifies
`ClauseID` and `Side`; the mapping is many-to-many. Source links remain typed
references to manifest-declared `{id, path, version, sha256}` pins and real
anchors. Their byte/hash/version/anchor checks establish source identity and
traceability, not semantic correspondence or a complete list of norms.
Clause IDs are authored stable keys, not heading text, translation, method
name or line count. Explicit sides prevent a passing happy path from standing
for conditions it did not exercise.

`CaseDefinition.Fixtures` carries `FixtureRef{ID, Category, Path, Role,
SHA256, RawBytes}`. All five string fields and `RawBytes` are required;
`SHA256` is 64 hexadecimal characters, and `RawBytes` is an explicit wire
boolean serialized as `false` or `true` (`true` marks raw-byte input). `Role`
is `input`, `expected`, `canonical`, `error` or `extra`.
Relative paths resolve from the domain specification root; an absolute path
must be explicit. The digest is checked against exact file bytes.
`corpus.Read(root, ref)` reads and validates the reference without interpreting
categories, decoding an unknown file format, or running a second test language.
Raw-byte fixtures stay bytes before UTF-8 processing; categories are generic
domain data, not Ktav-specific engine enums. A fixture is provenance/evidence,
never an independent requirement or compliance by itself.

### 13.4 Typed observations and exact comparison

Readable `Input`/`Actual`/`Expected` strings remain projections. Typed
`ontology.ObservedValue` distinguishes `text`, `bytes`, `bool`, `integer`,
`float`, `object`, `null` and `diagnostic`; `Fields` contain typed nested
values. `kind: "bool"` requires the typed JSON `bool` payload (`Bool *bool`):
a non-nil pointer preserves `false`, while an absent payload is not false.
Boolean values are not encoded in `Text` or `ScalarKind`. Bytes carry an
encoding and exact base64 payload; integers are decimal strings; binary64
`FloatBits` are 16 hexadecimal IEEE-754 bits. Diagnostic data keeps `Code`,
optional `Class`/`Reason`/one-based `Line` and optional half-open byte
`Span{Start, End}`.

At the recorder boundary the raw-payload mirror is `hotamspec.TypedValue`,
including `Bool *bool` with the same `bool` JSON field and absent-versus-false
semantics. It is distinct from the existing generic
`hotamspec.ObservedValue[V]` summary wrapper, and `Observed(value,
observations...)` remains unchanged. `Bytes([]byte)`, `Text(string)`,
`Integer(string)`, `Float64Bits(float64)`, `Scalar(kind string, value any)`,
`Diagnostic(DiagnosticValue)` and `Object(map[string]TypedValue)` construct
typed raw values; `Scalar("bool", false)` uses `Bool`, not text. Raw
observations supplement, not replace, readable values.
Missing fields stay absent, distinct from zero, empty or null. In particular,
invalid UTF-8 is never round-tripped through a replacement-character string.

Typed equality is exact structural identity: no implicit tolerance,
normalization or coercion. `Float64Bits` distinguishes signed zero and NaN
payloads; Integer and Text are different types. Error code/class/reason,
line and byte span are distinct fields. Only record positions and properties
the producer actually supplied; do not invent diagnostics or an ordering for
map data that transport did not preserve.

### 13.5 Strength, applicability, profiles and precedence

`Strength` expresses authored `MUST`, `SHOULD` or `MAY`, not an execution
verdict. `Applicability{Operations, Profiles, Features}` is evaluated from
the declared selected operation/case/profile context: non-empty classes are
ANDed, values within Operations or Profiles are ORed, and every declared
Feature is required. Empty applicability is universal. Do not derive it from
a failed output. A non-applicable selection is reported as such, not as
verified or unreachable.

`Profile` has stable `ID`, `Operations`, `Features`, `IntegerMin`,
`IntegerMax`, `FloatDomain`, `Rounding`, optional `PreservesOrder` and
string-valued `Capabilities`. Profile/capability declarations describe
selection context, not an observed implementation result. Authored
`unsupported_recommendation`, `unreachable` and `unverified` qualifications
require rationale; unsupported/unreachable also require source links, and
unreachable requires an explicit profile. They do not erase observed
discrepancy.

`PrecedenceLink{Target, Scope, Applicability}` is a distinct typed ordering
relation. It is not method/source file order and is not `depends_on`. A
strict cycle within a declared scope is structurally invalid. The priority
norm itself still needs an atom, and a behavioral priority finding requires
an actually observed competition witness: matched conditions and selected
branch are preserved only when the producer recorded them. A happy path for
each branch separately does not prove which rule wins when several match.
No backend trace is invented.

### 13.6 Composition, audit and reports

`Composition{ID, Components}` describes a selected implementation
composition. Each `Component` carries `ID`, free declared non-empty `Role`,
`Version`, `SHA256` and `Measured`. Runtime evidence separately records
caller-supplied `ArtifactContext.Target`, `.Operation`, `.Producer` and
`.Components []Component`; the recorder stores only the component metadata
actually passed by the test and orders that list deterministically. Manifest
declarations do not fabricate runtime measurements. A direct SDK target and
an adapter-adjusted/composed target remain distinct observations. A mismatch
or missing measurement is reported; no component is automatically blamed.

`ontology.ValidateConformance(g)` validates declaration structure.
`conformance.Audit(g, executions)` reports structural assessments relative to
the explicit clause/profile/case/composition inventory. The report distinguishes
clause decomposition/source/sides, atoms/methods, cases/execution/verdict,
profile qualifications, precedence and component provenance. Its issue IDs
include `clause_missing_decomposition`, `clause_missing_side`,
`clause_missing_source`, `atom_missing_method`, `atom_missing_cases`,
`case_missing_execution`, `case_unverified`, `case_discrepancy`,
`case_target_mismatch`, `case_profile_mismatch`, `case_metadata_conflict`,
`source_unverified`, `profile_not_applicable`, `profile_unsupported`,
`profile_unreachable`, `profile_unverified`, `precedence_cycle`,
`precedence_unwitnessed`, `precedence_discrepancy`, `composition_unmeasured`
and `composition_fingerprint_changed`. A real failure/discrepancy takes
precedence over applicability and authored qualifications.

The named self-hosted structural carriers are `check_language_bundle_complete`
(source-language block completeness, only when more than one language is
declared), `check_language_outputs_current` (the complete expected localized
output bundle whenever a language list is explicitly declared) and
`check_conformance_audit` (declared rule/case/conformance data through
structural validation and the audit API). That audit is triggered only by
`conformance.rule_cases`, declared conformance clauses/profiles/compositions,
or requirement `atom_kind`, `cases`, `clause_links`, `strength`,
`applicability` or `precedence` fields. `check_language_outputs_current` is the
stable postprocess registry hook in `internal/invariants/language_freshness.go`;
the actual document comparison is wired by
`cmd/hotam/language_freshness_wiring.go:checkLanguageOutputsCurrentReal`.
The postprocessor shares phase-one violation/evidence state, and localized
checks own their outputs rather than inheriting duties from old opt-ins.
`hotam all-violations` reports invariant violations and
`hotam evidence --json --write` emits observations/audit data without making a
failed execution green. `RequirementResult` and findings retain
`ClaimTexts`/`AtomKind` and case/profile/target/producer/typed values in one
shared evidence model. Locale selection does not change raw comparisons or
finding identity; changed source or case data continues to follow normal
fingerprint/review rules.

No check in this contract proves that a translation has the same meaning as
another, that an inventory contains every natural-language norm, that a
corpus is exhaustive, that passing observed cases prove universal behavior,
or that a particular implementation layer is to blame. Those are human
semantic review decisions, not claims of structural conformance.

### 13.7 Implemented API and command boundaries

- `gate.NewAtomSourceIndex(specRoot)` preserves the legacy/plain one-language
  meaning. `gate.NewAtomSourceIndexForGraph(g)` returns a graph-configured
  index using invocation-local languages, source root and `Conformance.RuleCases`.
  `(*gate.AtomSourceIndex).Resolve(subject)` returns an `AtomSource` with
  legacy `Phrase`, localized `Phrases`, per-language `PhrasePositions`, AST
  method and source positions. `(*gate.AtomSourceIndex).DeriveClaims(artifact)`
  returns `(ontology.LocalizedText, error)`; `DeriveClaim` returns the selected
  primary/default phrase. `selfspec.DiscoverAtoms` scans with
  `self_executing_atoms`; rule artifacts additionally require
  `conformance.rule_cases`. Each source package is recorded once regardless
  of locale count.
- Exported `gate.AtomArtifact` decodes recorder `req_id`, `test`, `mode`,
  `title`, `verdict` and `steps`, plus `Case *AtomCaseContext` and typed
  `CaseInput` / `CaseExpected`. `AtomArtifact.CaseDefinition(fileQualifiedTest)`
  projects declared recorder metadata, input and independent expected value;
  it never uses the SUT actual as an oracle.
- `gate.CollectAtomExecutionSnapshot(g)` collects package runs, source data and
  case tests once. Discovery, SPEC rows, evidence and atom checks consume that
  snapshot; adding a locale does not execute the package again.
  `gate.CollectSpecRowsFromSnapshot(g, snapshot)` derives shared rows;
  `gate.CollectSpecRows(g)` remains the standalone convenience path.
  `gate.BuildSpecFromRowsForLanguage(g, rows, language)` strictly renders one
  view without execution. `gate.BuildSpecDocumentsFromRows(g, rows)` renders
  all locale views from those rows and returns a path/content map or error.
  The legacy `gate.BuildSpecFromRows(g, rows) string` retains its signature
  and panics with the original render error rather than returning fallback or
  empty content. `generator.BuildLocalizedDocuments(g, domainName, repoRoot,
  today)` returns the other localized document paths/content. `docbundle.NewLayout`
  centralizes safe names for documents, SPEC indexes/shards, crystals and
  owned-output cleanup.
  Localized renderer keys under `docs/gen/` are domain-relative; keys under
  `framework/` are project-relative. `docbundle.ResolveOutputPath` confines both
  inventories and rejects separately published paths; publication refuses
  authored destination content before writing the bundle.
- The localization leaf exposes `localization.Supported(language)`,
  `localization.Text(language, sourceTemplate, args...)` and
  `localization.Lookup(language, sourceTemplate)`. `Lookup` returns a typed
  `*localization.MissingTranslation`; strict bundle builders convert missing
  fixed keys into errors. These APIs translate fixed service/catalog text
  only, never completed documents or authored data.
- `ontology.ValidateConformance(g)` validates declaration structure;
  `conformance.Audit(g, executions)` assesses recorded cases relative to the
  explicit inventory; `corpus.Read(root, ref)` validates and reads exact
  fixture bytes. `hotam evidence --json --write` exposes observations/audit
  reports; `hotam all-violations` exposes structural invariant failures.
- Self-hosted carriers live in the hand-maintained `internal/selfspec`
  registry. Project them with `hotam sync-self` in dry-run mode, inspect the
  proposed diff/hash, then use the printed hash with `--confirm-hash` to
  synchronize `graph.json`. Do not hand-edit that graph.

## 14. Atoms in the self-hosting domain

1. **Two layouts.** The atom pipeline (`internal/gate/atom_source.go`, `internal/gate/spec_build.go`,
   `internal/selfspec/atom_derive.go`) reads either a consumer domain, a separate `spec/go.mod` module with its subjects
   and tests in `spec/model/` and the recorder at `<module>/hotamspec`, or an explicit list of packages of the root
   module. The second layout exists for `domains/hotam-spec-self`, which has neither `spec/` nor a module of its own: its
   code lives in the repository's root module (`internal/...`). The consumer layout is unchanged by it.

2. **Switching it on.**
   - The manifest declares `self_executing_atom_packages: ["internal/localization", ...]`, the list of root-module
     packages (`SelfExecutingAtomPackages`), and `atom_recorder_import_path`, the recorder's import path
     (`AtomRecorderImportPath`; in this repository `internal/recorder/canon`, package `hotamspec`). With them
     `newAtomSourceIndex` reads the root `go.mod` instead of `spec/go.mod`.
   - The walk of subjects and the discovery of tests follow that list instead of `spec/model`.
   - `implemented_by`/`verified_by` keep the `file:symbol` format relative to the module root; the resolving invariants
     (`check_fact_method_has_phrase` and others) reuse the same `AtomSourceIndex`.
   - `hotam sync-self` (`cmd/hotam/sync_self.go`) merges the registry of handwritten literals `selfspec.Requirements`
     with the result of `selfspec.DiscoverAtoms` (`mergeAtoms`) before `SyncGraph`: atoms are added, overrides are
     matched by `implemented_by[0]`, as in `sync-domain`. `gen-spec` adds no atom that is not in the graph yet, and
     `hotam gaps` shows such atoms, in both layouts. The places where the engine treats its own domain differently are listed
     with their reasons in `internal/selfcheck/self_hosting_branches_test.go`. To replace a handwritten requirement with an atom, move the old
     one to REJECTED and give the atom `replaces` (the graph is append-only).

3. **The atoms today:** `internal/rules` holds the rules of a well-formed graph as methods of small objects (a conflict's
   sides, a decision and its decider, a state machine), each with "yes" and "no" examples (`WithCase`);
   `internal/freshness` holds the review calendar and `internal/localization` the catalogue. The checks in
   `internal/invariants` call the rules for every node, so the condition is written once. A page whose every requirement
   is an atom is rendered like a consumer's rule page: grouped by object, with a table of examples
   (`domains/hotam-spec-self/docs/gen/spec/internal/rules.md`).

4. **Which form a requirement takes.** The same table serves the framework and a consumer's domain; `COVERAGE.md` counts the
   requirements of each form.

   | Form | When | Where the text comes from | What runs | What it proves |
   |---|---|---|---|---|
   | `Fact` | an object has one observable value | the method's phrase and the value | the method | the value |
   | `Holds` | an object answers yes or no | the method's phrase, `// not:` for the "no" | the method | this one case |
   | `Fact` or `Holds` with `WithCase` | the answer depends on the fields | the phrase and a table of cases | the method on every case | the listed cases, not all possible ones |
   | `NewScenario` | several steps in order: a write, a rollback, a sync | the recorded steps | the operation itself | this course of events |
   | `check_*` | the graph as a whole, files, links to code | written by hand, promises no more than the check does | the check, on the real graph | the state of this graph |
   | prose, `INHERENTLY_PROSE` | conduct of people and agents | written by hand | nothing | nothing; a person judges |
   | prose with `blocked_on` | the feature does not exist yet | written by hand | nothing yet | nothing yet |

   - **One decision, one atom.** If the working code reports the parts of a rule separately, each part is an atom of its own.
     A method that joins them is an atom only when the working code calls it as a whole.
   - **The working code calls the atom.** A check that asks every node the same question calls the method and never repeats
     its condition; the atom names that check in `enforced_by`.
   - **Behaviour is built from atoms.** Fact, rule, decision, action, result, each calling the ones before it:
     [the pattern and its example](DESCRIBING-ANY-SPEC.md#behaviour-fact-rule-decision-action-result).
   - **No wrappers for the count.** An atom exists because something decides by it. A method written only so that a
     requirement has one proves nothing: leave the requirement in the form it has.
   - **A requirement that promises more than its atom keeps its own proof.** Extract the decision inside it as a new atom;
     do not hand the atom the wider requirement's id.
