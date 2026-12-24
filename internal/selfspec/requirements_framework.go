// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Framework Content-Free Discipline.
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-committed-code-no-home-writes", ontology.Requirement{
	ID:             "R-committed-code-no-home-writes",
	Claim:          "Committed framework Go source (internal/*, cmd/hotam/*) shall never reference the host home directory co-located with a filesystem-write sink -- the framework writes only within its launch directory, never into the host home.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "SPLIT from R-work-within-launch-dir 2026-07-13 (task #115, decision brief docs/reviews/2026-07-13-category-c2-decision-brief.md section 6 option (a')): the original 'operator shall confine all file mutations to its launch directory' claim bundled two genuinely different things -- (1) committed framework CODE that writes into the host home (statically, mechanically checkable: an AST scanner over committed source), and (2) a live agent shelling out at RUNTIME through bash/tool-calls to touch the home dir (not statically checkable -- discipline of prose). This atom is the structural/mechanically-checkable half (1); the residual live-conduct half (2) stays at R-work-within-launch-dir (now INHERENTLY_PROSE, same category as R-agent-conduct-is-rules-not-tests). The original enforcement was a Python AST scanner (tests/test_launch_dir_write_scope.py, ENFORCED 2026-07-10) that was NOT carried forward into the Go port (reverted to PROSE 2026-07-12); this atom re-ports that scanner to Go. Resolver verdict 2026-07-05 stands verbatim (from the original why): the framework is a guest in the host's home -- it lives strictly within the repository it was launched in; everything outside is sovereign and untouched absent an explicit user request. Trigger for the original rule: the operator once proposed setup_context_hook.py --patch-global --apply, which patched the global host configuration (a host-sovereignty violation that a host update overwrites anyway). EXACT MECHANICAL RULE (enforced by TestLaunchDirWriteScope_NoHomeWriteColocation in internal/selfcheck/launch_dir_scope_test.go): for every NON-TEST, NON-TESTDATA .go file under internal/ and cmd/hotam/, no function body may contain BOTH a home-directory reference (os.UserHomeDir(), os.Getenv(\"HOME\"), os.Getenv(\"USERPROFILE\"), or a string literal starting with \"~/\") AND a filesystem-write sink (os.WriteFile/Create/Mkdir/MkdirAll/Remove/RemoveAll/Rename/Symlink/Chmod); the conjunction within one *ast.FuncDecl body is the hit (same-function co-location, the scope within which a computed home path can flow into a write -- matches the spirit of the original Python scanner). os.OpenFile is deliberately excluded (read-or-write; the explicit write primitives cover the unambiguous case); os/user.Current().HomeDir is out of scope today (this repo imports neither, and would only matter under the same conjunction). The framework tree currently has ZERO home-directory references (verified 2026-07-13), so the scan is green today and fails RED the moment a committed function computes a home path next to a write sink. Refines R-work-within-launch-dir (the broad launch-dir principle, whose live-conduct residual carries the genuinely-unobservable half).",
	Assumptions:    nil,
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-work-within-launch-dir"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestLaunchDirWriteScope_NoHomeWriteColocation"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-13",
	SettledAt:      "2026-07-13",
	SourceRefs:     nil,
	DeclOrder:      0,
})

var _ = Requirements.MustRegister("R-content-free-framework", ontology.Requirement{
	ID:             "R-content-free-framework",
	Claim:          "spec/src/hotam_spec/ shall contain ZERO business content — no example requirements, no example axes, no seed graph.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES split into R-content-free-no-business-data + R-content-free-no-examples + R-content-free-no-seed-graph (D1, decided by domain-user 2026-06-30) — (was: Hotam-Spec is a blank kit. Business content lives under spec/content/; the worked example is a test fixture. REPLACES the earlier design where seed data lived in src/hotam_spec/graph.py.)",
	Assumptions:    []string{"A-content-free-honest"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-seed-in-src"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"test_content_free.py"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      3,
})

var _ = Requirements.MustRegister("R-content-free-no-business-data", ontology.Requirement{
	ID:             "R-content-free-no-business-data",
	Claim:          "The framework Go packages (internal/*, cmd/hotam/*) shall ship no business data (no example requirements, no example axes, no business stakeholders).",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Atom of R-content-free-framework (no-business-data concern). D1 split decided by domain-user 2026-06-30. The framework packages (internal/*, cmd/hotam/*) ship no business data: all requirements, axes, and stakeholders live exclusively in per-domain graphs (domains/*/graph.json). Business data in the framework packages would couple them to a specific domain, violating content-free neutrality. PROSE (not ENFORCED): the no-business-data enforcer is not yet implemented (historically test_content_free.py::test_no_domain_instances_in_tensio_src). ENFORCED 2026-07-13: TestContentFree_NoBusinessData in internal/selfcheck/contentfree_test.go mechanically verifies this claim by static source scan: a denylist of business axis slugs plus non-canonical stakeholder IDs (sourced from the live business graph, with the canonical reader-role contract exempt) is matched against string literals in non-test framework source. settled_at RESTORED 2026-07-13 from git HEAD 9af0176 (pre-corruption value) after a mutate.go bug this session silently reset it on content-only updates; see task #84.",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-content-free-framework"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestContentFree_NoBusinessData"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      104,
})

var _ = Requirements.MustRegister("R-content-free-no-examples", ontology.Requirement{
	ID:             "R-content-free-no-examples",
	Claim:          "The framework shall not include illustrative example graph content in its source modules, keeping worked examples in domain graph.json files that are the user's own content.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Atom of R-content-free-framework (no-examples concern). D1 split decided by domain-user 2026-06-30. WHY: example data in source drifts from the user's real content and misleads adopters into thinking it is real content. This holds by construction: all business content lives in domains/<name>/graph.json loaded by internal/loader at runtime, never compiled into the framework source. ENFORCED 2026-07-13: TestContentFree_NoExamples in internal/selfcheck/contentfree_test.go mechanically verifies this claim by static source scan: no populated graph-node composite literal (Requirement/Conflict/Axis/Stakeholder/...) may appear outside the two content-intake boundaries internal/proposal and cmd/hotam/init_cmd.go. settled_at RESTORED 2026-07-13 from git HEAD 9af0176 (pre-corruption value) after a mutate.go bug this session silently reset it on content-only updates; see task #84.",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-content-free-framework"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestContentFree_NoExamples"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/loader/loader.go"},
	DeclOrder:      105,
})

var _ = Requirements.MustRegister("R-content-free-no-seed-graph", ontology.Requirement{
	ID:             "R-content-free-no-seed-graph",
	Claim:          "The framework shall not embed a seed TensionGraph -- LoadGraph (internal/loader) discovers the user's graph by convention from domains/<name>/graph.json.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Atom of R-content-free-framework (no-seed-graph concern). D1 split decided by domain-user 2026-06-30. WHY: a baked-in seed graph forces every adopter to delete example data before starting, and risks silent merge conflicts. This holds by construction: internal/loader/loader.go (LoadGraph) reads domains/<name>/graph.json from disk; no graph content is compiled into the framework source. ENFORCED 2026-07-13: TestContentFree_NoSeedGraph in internal/selfcheck/contentfree_test.go behaviorally verifies this claim: loader.LoadGraph on an empty graph yields zero nodes (no seed injection) and round-trips a one-stakeholder/one-requirement graph exactly, proving the loader reads from disk and embeds no seed graph. settled_at RESTORED 2026-07-13 from git HEAD 9af0176 (pre-corruption value) after a mutate.go bug this session silently reset it on content-only updates; see task #84.",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-content-free-framework"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestContentFree_NoSeedGraph"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/loader/loader.go"},
	DeclOrder:      106,
})

var _ = Requirements.MustRegister("R-content-layout-evolution", ontology.Requirement{
	ID:             "R-content-layout-evolution",
	Claim:          "Domain content shall live in per-domain directories under domains/<name>/graph.json, with multi-domain federation implemented via the domains/ layout.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "M8 + M9. DECIDED 2026-06-30: the multi-domain layout (domains/<name>/graph.json + manifest.json + agents/director/) makes the 'one file or split?' question moot -- the answer is per-domain directories, each owning its own graph.json, with gen-spec discovering all of them. domains/<name>/graph.json is the graph source, internal/loader (LoadGraph) discovers it, and `hotam gen-spec` (internal/generator) regenerates docs/gen/*.md from it (superseding the earlier single-file content graph). ENFORCED by check_domain_manifest_exists_and_importable (internal/invariants/domain_structure.go). settled_at RESTORED 2026-07-13 from git HEAD 9af0176 (pre-corruption value) after a mutate.go bug this session silently reset it on content-only updates; see task #84. DEMOTED to PROSE (audit 2026-12-24, P0-3): the named check was an empty stub that could never report a violation.",
	Assumptions:    []string{"A-bootstrap-self-applies", "A-graph-fits-memory"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	BlockedOn:      "blocked on a check of the domains/ layout on disk; it does not exist yet",
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/loader/loader.go", "internal/invariants/domain_structure.go", "cmd/hotam/gen_spec.go"},
	DeclOrder:      17,
})

var _ = Requirements.MustRegister("R-core-imports-stdlib-or-hotam-spec-only", ontology.Requirement{
	ID:             "R-core-imports-stdlib-or-hotam-spec-only",
	Claim:          "Every import in the core Go packages (internal/*, cmd/hotam/*) shall resolve to the Go standard library or the hotam module itself -- no third-party backend/runtime dependency.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Wave 1 mechanical-honesty pass (2026-07-02): R-backend-scope (PROSE, M37 resolver verdict) makes the broader design-stance claim that the core stays backend-neutral 'by construction' and names no target backends -- a claim that is largely a prose non-decision (declining to build an OperatorBackend protocol), not itself machine-checkable end-to-end. But the CONSTRUCTION half of 'by construction' IS mechanically checkable: go.mod has zero third-party require directives (module github.com/PHPCraftdream/HotamSpecGo, go 1.25.0, no dependencies), proving every internal/* and cmd/hotam/* import resolves to stdlib + the hotam module itself. Split out as its own atom so this narrow, mechanical guarantee can honestly reach ENFORCED while R-backend-scope itself remains PROSE. The automated AST import-scan enforcer is not yet implemented (historically test_backend_neutral_scope.py); the property is structurally verifiable via go.mod today. ENFORCED 2026-07-13: TestCoreImports_StdlibOrHotamSpecOnly in internal/selfcheck/imports_test.go mechanically verifies this claim by static source scan: every import path in every .go file under internal/ and cmd/hotam/ resolves to the Go standard library or the github.com/PHPCraftdream/HotamSpec module (go.mod has zero require directives). settled_at RESTORED 2026-07-13 from git HEAD 9af0176 (pre-corruption value) after a mutate.go bug this session silently reset it on content-only updates; see task #84.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-backend-scope"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestCoreImports_StdlibOrHotamSpecOnly"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"go.mod"},
	DeclOrder:      218,
})

var _ = Requirements.MustRegister("R-core-periphery-import-ratchet", ontology.Requirement{
	ID:             "R-core-periphery-import-ratchet",
	Claim:          "A core module (ontology / graph / proposal / invariant layer) shall never import a periphery module (attention, reflection, generator-internal) -- the core/periphery dependency arrow points one way only.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Intra-package sibling of R-core-imports-stdlib-or-hotam-spec-only (which guards the INTER-package arrow). Not yet implemented: the automated AST import-ratchet enforcer does not exist (historically spec/tests/test_core_periphery_import_direction.py, a static import scan mirroring test_backend_neutral_scope.py, that proved the core was clean plus a negative control proving the scanner was not vacuous). The property holds structurally in the current dependency graph (internal/ontology, internal/invariants, internal/proposal as core; internal/diagnose, internal/generator as periphery) but no automated enforcer exists yet. ENFORCED 2026-07-13: TestCorePeriphery_ImportRatchet in internal/selfcheck/imports_test.go mechanically verifies this claim by static source scan: no non-test file in a core package (internal/{ontology,loader,proposal,invariants}) imports a periphery consumer package (internal/{diagnose,generator,query,freshness}). settled_at RESTORED 2026-07-13 from git HEAD 9af0176 (pre-corruption value) after a mutate.go bug this session silently reset it on content-only updates; see task #84.",
	Assumptions:    []string{"A-core-periphery-layering-holds"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestCorePeriphery_ImportRatchet"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-10",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology", "internal/invariants", "internal/proposal"},
	DeclOrder:      272,
})

var _ = Requirements.MustRegister("R-framework-claude-md-is-domain-free", ontology.Requirement{
	ID:             "R-framework-claude-md-is-domain-free",
	Claim:          "The root `CLAUDE.md` shall contain only framework-level content, referencing domains exclusively through the DOMAIN-MAP block.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES R-claude-md-consolidates-when-single-agent. The claim 'root CLAUDE.md shall contain only framework-level content' contradicts the current single-file design: root CLAUDE.md now deliberately embeds the active domain's CONSTITUTION, EMBEDDED-THINKING, and EMBEDDED-TOOLS content directly (task #101), not merely a DOMAIN-MAP index. Domain-purity-of-root was the correct discipline under the old two-file (root + per-domain) model; under the consolidated single-file model it is superseded by the discipline that domain content lives in clearly sentinel-delimited generated blocks within the one file, per R-claude-md-consolidates-when-single-agent. — (was: Mixing domain atoms into the framework CLAUDE.md recreates the single-file coupling that domain isolation is designed to break. The DOMAIN-MAP block is a generated index (R-domain-map-generated), not inline content; every domain-specific atom stays inside domains/<name>/. ENFORCED in P17 by test_framework_claude_md_no_domain_atoms.)",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"test_framework_claude_md_no_domain_atoms"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      161,
})

var _ = Requirements.MustRegister("R-framework-owned-by-no-agent", ontology.Requirement{
	ID:             "R-framework-owned-by-no-agent",
	Claim:          "The framework body (`internal/` package tree) shall be owned by no single agent -- it is shared infrastructure any agent's code may import.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Second half of the split R-agent-imports-framework (R-requirement-claim-is-atomic). This is a non-code ownership/governance stance about the framework body -- distinct from the mechanically-checkable import-direction fact already split out as R-agent-code-imports-framework. No check_* can verify 'owned by no single agent' -- ownership is a governance convention (no per-agent CODEOWNERS-style claim exists anywhere in the repo, and none should), so this stays honestly STRUCTURAL/INHERENTLY_PROSE, carried by the fact that the framework package (internal/) has exactly one owner field (framework-author, the framework's own resolver) and no agent directory declares or claims exclusive ownership of any internal/ module. The framework body is the `internal/` package tree (module github.com/PHPCraftdream/HotamSpecGo; historically a Python hotam_spec.* package). Landed as the missing REPLACES target flagged in the Wave 2 review. REPOINTED 2026-07-02 (Wave 7 move 4): assumptions moved from A-content-free-honest to A-framework-shared-infra-no-owner, which names this requirement's actual premise. settled_at RESTORED 2026-07-13 from git HEAD 9af0176 (pre-corruption value) after a mutate.go bug this session silently reset it on content-only updates; see task #84.",
	Assumptions:    []string{"A-framework-shared-infra-no-owner"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-agent-imports-framework"}},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      222,
})

var _ = Requirements.MustRegister("R-framework-shared-docs-generated", ontology.Requirement{
	ID:             "R-framework-shared-docs-generated",
	Claim:          "The framework shall generate thinking/*.md and tools/*.md deterministically from the methodology section registry and tool registry (the single source of truth).",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Shared docs are the single authoritative reference for framework thinking and tool usage across all agents and domains. Generating them deterministically from the registries ensures they cannot drift from the code (R-drift-structurally-impossible). BuildThinkingDocs (internal/generator/thinkingdocs.go) renders one Markdown doc per methodology.Sections entry, and BuildToolDocs (internal/generator/tooldocs.go) renders one per methodology.Tools entry; both are called by gen-spec (cmd/hotam/gen_spec.go) which writes them to domains/<name>/docs/gen/thinking/<slug>.md and domains/<name>/docs/gen/tools/<command>.md. The registries (internal/methodology) are the single source of truth (historically the Python module docstrings and argparse --help output). The ENFORCED label is backed by TestBuildThinkingDocsCountMatchesSections (internal/generator/thinkingdocs_tooldocs_test.go), which verifies the thinking-docs count matches the section registry. settled_at RESTORED 2026-07-13 from git HEAD 9af0176 (pre-corruption value) after a mutate.go bug this session silently reset it on content-only updates; see task #84.",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildThinkingDocsCountMatchesSections"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/thinkingdocs.go", "internal/generator/tooldocs.go", "cmd/hotam/gen_spec.go"},
	DeclOrder:      165,
})

var _ = Requirements.MustRegister("R-framework-suite-domain-independent", ontology.Requirement{
	ID:             "R-framework-suite-domain-independent",
	Claim:          "The framework test subset shall pass green under ANY active domain, or none, independent of which business domain is pinned.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Resolver doctrine (verdict #8, verbatim): 'Бизнес всегда должен думать, что фреймворк работает. Быть рабочим — ответственность фреймворка.' The framework must PROVE its health without depending on a particular business domain's content. This is the DIRECTIONAL guarantee the tiering (R-framework-suite-tiered) exists to serve. Not yet implemented: the suite runs via `go test ./...` with no framework/domain tier partition -- there is no marker registry, no build-tag partition, and no mechanism to re-run the framework subset under a foreign domain pin. The proof-at-wave-boundary discipline is carried manually. (Historically the Python suite partitioned into 'framework' and 'domain' tiers via a DOMAIN_COUPLED registry in spec/tests/conftest.py, making the framework tier selectable via `pytest -m framework` and runnable under a foreign active-domain pin.) PROSE (not ENFORCED): no enforcer exists; proving domain-independence requires a nested re-run under a foreign pin, not a single-run invariant. settled_at RESTORED 2026-07-13 from git HEAD 9af0176 (pre-corruption value) after a mutate.go bug this session silently reset it on content-only updates; see task #84.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-05",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      256,
	BlockedOn:      "blocked on test-tiering infrastructure — independence is only assertable once the partition exists",
})

var _ = Requirements.MustRegister("R-framework-suite-tiered", ontology.Requirement{
	ID:             "R-framework-suite-tiered",
	Claim:          "The test suite shall partition every collected test into exactly one of two responsibility tiers -- 'framework' (exercising internal/ mechanics) or 'domain' (asserting concrete self-domain content) -- so the framework tier is a separately selectable, self-contained subset.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Resolver doctrine (verdict #8, verbatim): being-working is the framework's OWN responsibility, its tests run 'до всего отдельно' -- first and separately. That is only possible if the framework tests are a named, selectable subset. Not yet implemented: the suite runs via `go test ./...` with no tier-partition mechanism -- there is no marker registry, no build-tag partition, and no collection-modification hook. (Historically the Python suite tagged each test framework-vs-domain via a centralized, auditable DOMAIN_COUPLED registry in spec/tests/conftest.py, making the framework tier selectable via `pytest -m framework` and the domain tier via `pytest -m domain`; before that partition the suite hard-coded self-domain content (C3): under a foreign active-domain pin 18 tests reddened because they assumed self-domain atoms/structure.) PROSE (not ENFORCED): no enforcer exists. settled_at RESTORED 2026-07-13 from git HEAD 9af0176 (pre-corruption value) after a mutate.go bug this session silently reset it on content-only updates; see task #84.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-05",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      255,
	BlockedOn:      "blocked on test-tiering infrastructure (build tags / package layout, absent)",
})

var _ = Requirements.MustRegister("R-initiator-supplies-domain-content", ontology.Requirement{
	ID:             "R-initiator-supplies-domain-content",
	Claim:          "An agent shall receive its domain content from its initiator at boot and crystallize it into the domain code-spec (graph.json).",
	Owner:          "domain-user",
	Status:         "SETTLED",
	Why:            "Resolves C-8600b1b8 (core-vs-aspect: R-content-free-framework vs R-agent-never-lost, shared assumption A-prose-suffices). Resolver decision (domain-user, 2026-07-02), verbatim: «Агент должен получать от инициатора контент о своей области и должен его кристаллизовать в код-спеке». The framework itself stays content-free (R-content-free-framework unbroken -- it ships no business data) AND an agent dropped into a domain is never lost (R-agent-never-lost unbroken) because the INITIATOR (human resolver or calling process) supplies domain content at boot time, and the agent's job is to crystallize that supplied content into the domain's code-spec (domains/<name>/graph.json) via the existing proposal pipeline (internal/proposal + cmd/hotam land), not to invent it nor to find it absent. This is narrower than R-crystallize-knowledge-to-code (which covers crystallizing an operator's own working knowledge in general, source-agnostic); this requirement pins down the SOURCE of domain content specifically as the initiator-at-boot, closing the core-vs-aspect tension. REQUALIFIED 2026-07-02 (Wave 2 honesty pass): previously carried default enforceability=ENFORCEABLE, which listed it as closeable debt in UNENFORCED.md -- but no check_* can ever verify 'the initiator supplied content at boot' as a runtime event (it is a fact about a conversation/process outside the graph's own reach, not a property of the committed graph state). This is the same honesty class as R-ai-presents-not-decides and R-two-altitude-ontology: a real, permanent discipline that is INHERENTLY_PROSE, not ENFORCEABLE-but-unbuilt.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      210,
})

var _ = Requirements.MustRegister("R-seed-in-src", ontology.Requirement{
	ID:             "R-seed-in-src",
	Claim:          "The framework shall ship with a seed graph baked into spec/src/hotam_spec/graph.py so the demo runs without setup.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by R-content-free-framework. The framework must ship blank; the seed graph leaked business content (R-87, A-single-customer, axes like latency-vs-completeness) into the framework package, breaking the framework / content split.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      101,
})
