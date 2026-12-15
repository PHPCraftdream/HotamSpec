package generator

import (
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/localization"
)

// Static CLAUDE.md block content for blocks that carry no graph dependency:
// CONCEPT-MAP, AGENT-MAP (no agents exist yet) are pure functions of the
// framework's own source tree, not of the domain graph -- baking them here
// avoids re-implementing docstring scanning + live --help capture over the
// framework's Go source tree. MEDIATION-LOOP (renderMediationLoopText) has
// exactly ONE graph dependency, g.SelfHosting (task #347, RAC-C part 1):
// everything else about it is still a pure function of the framework's own
// source tree, so it is baked here alongside the graph-independent blocks
// rather than moved to claudemd.go's graph-driven renderers.
// OPERATOR-RECURSION is a template with one interpolation point (the active
// domain name). EMBEDDED-TOOLS and EMBEDDED-THINKING are NOT here — see
// RenderEmbeddedToolsBlock / RenderEmbeddedThinkingBlock in claudemd.go,
// which project them from internal/methodology's Tool / Section registries
// instead of hand-maintained text (the hand-maintained versions drifted
// stale: P1-6/TaskList #19 for tools, P1-1/Wave 4 for thinking).
//
// Each constant is the block's inner content -- the sentinel comment line
// plus body -- WITHOUT the BEGIN/END sentinel wrapper (WrapBlock adds that).
//
// Tool references below name the current Go CLI (`hotam <cmd>` /
// `go run ./cmd/hotam <cmd>`: gen-spec, what-now, apply-proposal, gate,
// all-violations). Steps with no Go command yet are marked as such rather
// than pointing at a command that does not exist in this build.

// mediationLoopTranslateSelfHostingNote is interpolated into the TRANSLATE
// step (task #347, RAC-C part 1) ONLY for the self-hosting domain
// (hotam-spec-self): a Requirement/Rejection outcome there is no longer a
// ProposedRequirement/ProposedRejection JSON file — RAC-B3's apply-proposal/
// land guard actively refuses that path on this domain — it is a Go
// declaration (CREATE) or edit (UPDATE) in internal/selfspec's
// requirements_<topic>.go files, landed with `hotam sync-self`. Every OTHER
// TRANSLATE outcome (Conflict, Assumption, ConflictTransition,
// OperatorBudget, EntityType, GateSignoffBatch, ReviewMark, ...) is
// untouched by RAC-B3 and keeps the plain Proposed* JSON path described
// above, self-hosting domain included.
const mediationLoopTranslateSelfHostingNote = " On THIS domain (hotam-spec-self, self-hosting): a Requirement or Rejection outcome is NOT a ProposedRequirement/ProposedRejection JSON file — `hotam apply-proposal`/`hotam land` refuse that path here by construction (RAC-B3's self-hosting lock). Instead, declare or edit the requirement as a Go `ontology.Requirement` literal in `internal/selfspec/requirements_<topic>.go`, then project it onto the graph with `hotam sync-self`; sync-self's default dry-run renders the pending diff for the resolver to read BEFORE any write (the PRESENT step below), exactly like a JSON proposal's PRESENT — only `--confirm-hash <hex>` after that render actually writes. Conflict, Assumption, ConflictTransition, OperatorBudget, EntityType, and journal outcomes (GateSignoffBatch, ReviewMark) are unaffected by this lock and stay on the ordinary Proposed* JSON path described above, on this domain too."

// mediationLoopFoundingCanvasStep6MiddlePath is interpolated into founding-
// canvas step 6 (task #347, RAC-C part 2; updated by task #367, RAC2 Phase
// C): the middle path for a NEW domain that wants Requirement-authorship-in-
// code from day one WITHOUT hotam-spec-self's own self-hosting authority-flip
// machinery (RAC-B's cmdSyncSelf gate 0 still refuses to run against any
// other domain — that specific command stays exclusive to hotam-spec-self).
// RAC2 (#365 `hotam vendor-ontology`, #366 `hotam sync-domain`, #367 this
// task's applyToGraph lock generalization) now gives a CONSUMER domain its
// OWN real equivalent, so this text no longer disclaims it as unimplemented.
// The plumbing is proven by internal/proposal's own test suite (the
// self-hosting-lock-shaped regression tests for RequirementsAuthorityCode),
// not by a real domain's adoption yet — task #367's own attempt to pilot
// this on domains/life was reverted by the resolver mid-task (a
// business-empty domain should not carry vendored spec/ plumbing before it
// has a real Requirement to justify it — see task #364's "empty domain = 0
// generated files" precedent), so this text deliberately does NOT claim any
// specific domain has adopted the path yet.
const mediationLoopFoundingCanvasStep6MiddlePath = " A NEW domain MAY instead take a middle path: author Requirement drafts from day one as `[]ontology.Requirement` literals in that domain's own `spec/requirements.go` (authorship lives in code immediately, mirroring hotam-spec-self's registry shape), then project them onto the graph through `hotam vendor-ontology` (vendors the minimal Requirement+Registry mirror into `spec/hotamontology/`) followed by `hotam sync-domain` (reads `spec/requirements.go` via `spec/registrydump/main.go` and merges it into graph.json, dry-run by default, `--confirm-hash <hex>` to write) — the domain's own equivalent of `hotam sync-self`, generalized in task #367 (RAC2 Phase C). Declaring `\"requirements_authority\": \"code\"` in the domain's `manifest.json` then locks `hotam apply-proposal`/`hotam land` out of hand-authoring Requirement/Rejection proposals for that domain, the same lock hotam-spec-self's own `self_hosting` flag applies to itself — the JSON proposal path is permanently closed for Requirement/Rejection once a domain opts in, authority living in `spec/requirements.go` alone. This path is OPTIONAL, and best adopted once a domain has at least one real Requirement to migrate — an empty domain should stay empty (no vendored spec/ scaffolding) until then."

func renderMediationLoopText(selfHosting bool) string {
	translateStep := "4. **TRANSLATE** — outcome → typed nodes: ProposedRequirement /\n   ProposedConflictTransition / ProposedRejection / ProposedConflict /\n   ProposedOperatorBudget / ProposedEntityType JSON, drafted as a `.json` file.\n   Tension found → Conflict node with axis + context + resolver, never a silent\n   edit (R-no-hand-edit-graph, R-conflict-is-connector-node)."
	if selfHosting {
		translateStep += mediationLoopTranslateSelfHostingNote
	}
	translateStep += "\n   Meta-language: the business author writes the source claim in plain\n   natural language, in ANY language — they never write or see reserved\n   tokens. When that source asserts a hard universal/prohibition modality\n   (always/never/must/must-not/only-any, in whatever language the business\n   used), the AGENT — not the author — embeds the matching literal ALL-CAPS\n   English reserved token (ALWAYS, NEVER, MUST, MUST NOT, ONLY, ANY) into the\n   ProposedRequirement claim text it drafts here, e.g. a source saying exports\n   \"must always be encrypted\" becomes the claim \"Exports MUST ALWAYS be\n   encrypted\"; in a source in another language only the token is English. This is\n   the same established pattern as RFC 2119's MUST/SHALL/SHOULD/MAY reserved\n   keywords in prose, except the embedding is an agent responsibility during\n   TRANSLATE, not an authoring convention imposed on humans. Markers help\n   `hotam confront` surface advisory lexical suspicions; shared authored links\n   strengthen relatedness, not semantic certainty. Only an explicit unresolved\n   Conflict carrier naming the affected requirements can block LAND pending\n   a recorded human decision."

	founding6 := "6. **Requirements, linked to that code and those tests** — each Requirement records\n   `implemented_by` (file:symbol, WHERE it is embodied) and `verified_by` (file:test, WHERE\n   it is proven); ENFORCED requires both, real and resolvable (R-spec-link-embodied-vs-proven,\n   R-enforced-requires-enforcer-or-authored-link). SETTLED without a code link is honest\n   roadmap debt, never silently claimed ENFORCED." + mediationLoopFoundingCanvasStep6MiddlePath

	return "<!-- (generated by `hotam gen-spec` — do not hand-edit) -->\n\n### Mediation loop (how ANY input is processed)\n\nEvery input — idea, request, bug, hypothesis — six steps.\nRead-only input (a question, an explanation, a status check) needs only ORIENT +\na direct anchor-cited answer — steps 2-6 are for graph/code changes\n(R-agent-conduct-is-rules-not-tests: legalize actual practice, not aspirational rigor).\n\n1. **ORIENT** — reload pulse: top action · debt · context (LIVE-STATE below).\n   Full list: `hotam what-now` (R-boot-reload-three-facts, R-agent-never-lost).\n   New to the domain? Read top-down: purpose (Domain Map below / the domain\n   manifest) → `spec/docs/gen/PIPELINE.md` (the whole, stage by stage — the\n   SECOND document after the Domain Map, R-domain-overview-projection) →\n   Constitution index below → details (`spec/docs/gen/REQUIREMENTS.md`,\n   `spec/docs/gen/TENSIONS.md`, …).\n2. **LOCATE** — find what input touches: Constitution index below for R-anchors,\n   `spec/docs/gen/TENSIONS.md` for conflict clusters, `spec/docs/gen/REQUIREMENTS.md` for\n   full claims + assumptions.\n3. **CONFRONT** — check input vs reality: which SETTLED claims contradicted?\n   which Assumptions rested on / killed? already rejected — scan\n   RECENTLY-REJECTED below, cite replacement, don't re-derive (anti-relitigation).\n   Tool: `hotam confront <candidate-text>` ranks the candidate's lexical overlap\n   against SETTLED claims (duplicate guard) and REJECTED history (anti-relitigation).\n   When the input cites a real-world event/deadline/party (a contractor's date, a real\n   security review, a real integration), ask first whether it blocks the MODEL\n   (graph/code/tests) or only the deployed reality it represents — if only the latter,\n   resolve it by modeling (a typed object with methods), not by waiting on the real\n   event, unless the domain's charter explicitly says otherwise.\n" + translateStep + "\n5. **PRESENT** — show resolver the proposal + anchors: resolves what, contradicts\n   what, replaces what. Resolver decides (R-ai-presents-not-decides).\n6. **LAND** — after approval:\n   `hotam apply-proposal <file.json> --domain <path> --today YYYY-MM-DD`\n   → regen (`hotam gen-spec`) → gate: `hotam gate <target-anchor>` selects a\n   targeted test subset; `go test ./...` (the full suite) is MANDATORY at\n   wave/commit boundaries — closure verifies triggering diagnosis gone via\n   `hotam what-now` / `hotam all-violations` (R-verify-closure-per-action).\n\nHotam-Spec is an authored-executable-specification discipline, not a\ncode generator: an agent who understands the domain writes the model, its\nbehavior, and its tests BY HAND, general-before-specific; the engine holds\nthe structural floor (real symbols, real tests, real links) and generates\nonly derived projections (REQUIREMENTS/MODELS/TRACEABILITY/COVERAGE.md, plus scenario-generated SPEC.md), never\nthe authored code itself (R-authored-spec-projections-are-derived).\n\nFounding a NEW domain follows this same general-to-specific canvas, 8 steps\n(R-domain-founded-in-wave-order):\n\n1. **Purpose, stakeholders, terminology** — manifest purpose/goals + Stakeholders + Axes.\n2. **Process and its scenarios** — a Process node naming stages, roles, and drives_entities.\n3. **Object model, by hand** (`spec/model/`) — the domain's aggregates/value-objects and\n   their fields, ALL models before any one model's detail (skeleton-first within the layer).\n4. **Operations, policies, invariants, by hand** (`spec/application/`, `spec/policy/`) — the\n   behavior the models above support: methods, gates, guards.\n5. **Executable scenario tests, by hand** (`spec/tests/`, or beside the code they exercise) — proving\n   the operations and invariants above actually hold. Each test pulls DOUBLE DUTY: it asserts\n   behavior via real method calls (t.Errorf/t.Fatalf) AND, when authored through the optional\n   `hotamspec` scenario recorder (`hotamspec.NewScenario` then `.Given`/`.When`/`.Then`/`.Value`),\n   it is ALSO the source of generated normative text — the recorded steps become the body of\n   SPEC.md (step 8). The recorder is vendored into the domain's `spec/hotamspec/` by the\n   `vendor-recorder` command. A plain `go test` run stays pure asserts (no artifact written), the\n   narrative captured only in the engine's record-mode (`hotam gen-spec --spec`). Opt-in per\n   domain via manifest `discipline: full`.\n" + founding6 + "\n7. **Assumptions and conflicts** — the tensions and context this domain rests on.\n8. **Generated documentation and coverage audit** — `hotam gen-spec` renders\n   `spec/docs/gen/PIPELINE.md`/REQUIREMENTS.md/MODELS.md/TRACEABILITY.md/COVERAGE.md from the\n   authored layers above; and renders SPEC.md (the normative body — Given/When/Then/Value\n   narratives from real verified_by test runs, never hand-written prose) when invoked as\n   `hotam gen-spec --spec`, the one projection requiring a real test execution and therefore\n   opt-in per run, whose staleness is then enforced by `check_spec_md_current`. Diff against\n   the domain's source prose right after step 1 — never only at the end.\n\nEach step closes with `hotam gen-spec` + a check of `spec/docs/gen/PIPELINE.md`\nbefore the next step opens. The structural floor the engine mechanically checks\n(R-authored-spec-links-mechanically-checked) — implemented_by/verified_by resolve to real\nauthored code, tests are not vacuous (no bare `t.Log`/`t.Skip` standing in for proof), no\nlink orphaned by a later edit — is distinct from the MIRROR audit (a human or LLM reading\nrequirement-claim against authored code+test to certify it actually proves THAT claim,\nnot just that a link resolves; R-structural-floor-vs-mirror-audit): the engine guarantees\nthe link is real, the mirror audit certifies it is right.\n\nWriting nothing = valid outcome (\"contradicts R-x; rejected as R-y — cite R-z\")."
}

func renderMediationLoopTextForLanguage(language string, selfHosting bool) string {
	text := renderMediationLoopText(selfHosting)
	text = strings.Replace(text, generatedHeaderComment, localization.Text(language, generatedHeaderComment), 1)
	for _, step := range []string{
		"1. **ORIENT**",
		"2. **LOCATE**",
		"3. **CONFRONT**",
		"4. **TRANSLATE**",
		"5. **PRESENT**",
		"6. **LAND**",
		"1. **Purpose, stakeholders, terminology**",
		"2. **Process and its scenarios**",
		"3. **Object model, by hand** (`spec/model/`)",
		"4. **Operations, policies, invariants, by hand** (`spec/application/`, `spec/policy/`)",
		"5. **Executable scenario tests, by hand** (`spec/tests/`, or beside the code they exercise)",
		"6. **Requirements, linked to that code and those tests**",
		"7. **Assumptions and conflicts**",
		"8. **Generated documentation and coverage audit**",
	} {
		text = strings.Replace(text, step, localization.Text(language, step), 1)
	}
	for _, phrase := range []string{
		"Every input — idea, request, bug, hypothesis — six steps.",
		"Read-only input (a question, an explanation, a status check) needs only ORIENT +\na direct anchor-cited answer — steps 2-6 are for graph/code changes\n(R-agent-conduct-is-rules-not-tests: legalize actual practice, not aspirational rigor).",
		"Hotam-Spec is an authored-executable-specification discipline, not a\ncode generator: an agent who understands the domain writes the model, its\nbehavior, and its tests BY HAND, general-before-specific; the engine holds\nthe structural floor (real symbols, real tests, real links) and generates\nonly derived projections (REQUIREMENTS/MODELS/TRACEABILITY/COVERAGE.md, plus scenario-generated SPEC.md), never\nthe authored code itself (R-authored-spec-projections-are-derived).",
		"Founding a NEW domain follows this same general-to-specific canvas, 8 steps\n(R-domain-founded-in-wave-order):",
		"Writing nothing = valid outcome (\"contradicts R-x; rejected as R-y — cite R-z\").",
	} {
		text = strings.Replace(text, phrase, localization.Text(language, phrase), 1)
	}
	return strings.Replace(text, "### Mediation loop (how ANY input is processed)", localization.Text(language, "### Mediation loop (how ANY input is processed)"), 1)
}

// embeddedThinkingText was removed in P1-1 (Wave 4): RenderEmbeddedThinkingBlock (claudemd.go) now projects the EMBEDDED-THINKING block from methodology.Sections directly — the static constant had drifted to 23 alphabetical entries while the registry grew to 29 sections.

// embeddedToolsText was removed in P1-6 (TaskList #19): the EMBEDDED-TOOLS
// block is no longer static hand-maintained prose. It had already drifted
// out of sync with reality (still listing `req`/`due`/`inspect`/`land` as
// not-yet-implemented after each got a real cmd/hotam command) by the time
// this was caught, which is exactly the failure mode a hand-maintained
// duplicate of the tool registry produces. RenderEmbeddedToolsBlock
// (claudemd.go) now projects the block from methodology.Tools directly, so
// this class of staleness is structurally impossible going forward.

// operatorRecursionTemplate has one interpolation point: the literal
// substring "hotam-spec-self" in the spawn-path line's --parent argument,
// replaced with the active domain name by RenderOperatorRecursionBlock.
const operatorRecursionTemplate = "<!-- (generated by `hotam gen-spec` — do not hand-edit) -->\n\n### Recursion (spawning sub-operators)\n\nSub-operator = THIS SAME seed, narrowed: same Role text + narrower scope line, same Mediation loop, thinking + constitution filtered by SCOPE prefixes (R-sub-agent-crystal-triad: scoped thinking + parent reference + scoped constitution).\n\n- One domain, zero active sub-agents → exactly ONE CLAUDE.md (this file). Sub-agent crystals materialize only at real spawn time (R-claude-md-consolidates-when-single-agent).\n- Spawn path: scaffold `domains/hotam-spec-self/agents/<name>/` with its own CLAUDE.md, scope, tools, agents (not yet implemented as a CLI command — create the directory and files by hand) → `hotam gen-spec` (fills scoped blocks) → hand off the sub-operator's crystal + task (spawn-log tooling not yet implemented; record the hand-off manually, R-task-spawn-log-runtime).\n- Delegate only when still over budget AFTER crystallizing (R-crystallize-before-split, R-context-bounded-delegation). Sub-operator returns CONCLUSIONS only — shared objects as explicit border, never raw context (R-delegation-conclusions-only)."

const conceptMapText = "<!-- (generated by `hotam gen-spec` — do not hand-edit) -->\n\n### Concept Map (§-anchors → defined / enforced / tested)\n\n| § | defined | enforced | tested |\n|---|---------|----------|--------|\n| **§Agent** | _(not yet mapped)_ | 3 checks | 4 tests |\n| **§Assumption** | `internal/ontology/assumption.go` | 1 checks | 4 tests |\n| **§Atoms** | _(not yet mapped)_ | _(none)_ | 1 tests |\n| **§Attention** | _(not yet implemented)_ | _(none)_ | 3 tests |\n| **§Axis** | `internal/ontology/axis.go` | 1 checks | 3 tests |\n| **§Closure** | _(not yet implemented)_ | 2 checks | 3 tests |\n| **§Conflict** | `internal/ontology/conflict.go` | 17 checks | 7 tests |\n| **§Conscience** | _(not yet mapped)_ | _(none)_ | 2 tests |\n| **§Constitution** | _(not yet mapped)_ | _(none)_ | 3 tests |\n| **§Context** | _(not yet mapped)_ | _(none)_ | 1 tests |\n| **§ContextBudget** | _(not yet mapped)_ | 1 checks | 3 tests |\n| **§Domain** | _(not yet implemented)_ | 7 checks | 7 tests |\n| **§Entity** | `internal/ontology/entity.go` | 12 checks | 6 tests |\n| **§Glossary** | `internal/generator/glossary_terms_data.go` | 1 checks | 3 tests |\n| **§Goal** | _(not yet mapped)_ | 2 checks | 2 tests |\n| **§Graph** | `internal/ontology/graph.go` | _(none)_ | 4 tests |\n| **§Invariants** | `internal/diagnose` | 47 checks | 29 tests |\n| **§Lifecycle** | `internal/ontology/lifecycle.go` | 10 checks | 8 tests |\n| **§Loop** | _(not yet mapped)_ | _(none)_ | _(none)_ |\n| **§Operator** | `internal/ontology/operator.go` | 2 checks | 5 tests |\n| **§Process** | `internal/ontology/process.go` | 4 checks | 4 tests |\n| **§Proposal** | `internal/proposal` | 1 checks | 7 tests |\n| **§Reflection** | _(not yet implemented)_ | _(none)_ | 2 tests |\n| **§Requirement** | `internal/ontology/requirement.go` | 13 checks | 9 tests |\n| **§Scope** | _(not yet implemented)_ | 1 checks | 1 tests |\n| **§Signoff** | `internal/ontology/signoff.go` | 2 checks | 2 tests |\n| **§Stakeholder** | `internal/ontology/stakeholder.go` | 2 checks | 6 tests |\n| **§Tick** | _(not yet mapped)_ | _(none)_ | 1 tests |\n| **§Ticket** | _(not yet mapped)_ | _(none)_ | _(none)_ |"

const agentMapText = "<!-- (generated by `hotam gen-spec` — do not hand-edit) -->\n\n### Agent Map\n\n_(no sub-operators yet)_"
