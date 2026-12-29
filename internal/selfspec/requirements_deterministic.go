// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Determinism, Drift, and Store.
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-constituting-requirements-converge", ontology.Requirement{
	ID:            "R-constituting-requirements-converge",
	Topic:         "principles",
	Owner:         "framework-reviewer",
	Why:           "The constitution presents settled requirements as truth, so an unresolved conflict between two of them would make it incoherent. This binds only the self-hosting graph: in a business domain such a conflict is a normal held tension awaiting its resolver.",
	Assumptions:   []string{"A-bootstrap-self-applies"},
	EnforcedBy:    []string{"check_constituting_not_in_unresolved_conflict"},
	CreatedAt:     "2026-06-30",
	SettledAt:     "2026-07-12",
	ImplementedBy: []string{"internal/rules/signoff.go:Standoff.IsConverged"},
})

var _ = Requirements.MustRegister("R-constitution-is-index", ontology.Requirement{
	ID:    "R-constitution-is-index",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "The constitution shall be an index, not a catalog: it does not repeat requirement claims, docs/gen/AGENT-CONTEXT.md lists each indexed SETTLED requirement by id, and full claims stay in docs/gen/REQUIREMENTS.md.",
		"ru": "Конституция — указатель, а не каталог: формулировок требований она не повторяет, docs/gen/AGENT-CONTEXT.md перечисляет вошедшие в неё утверждённые требования по id, а полные формулировки остаются в docs/gen/REQUIREMENTS.md.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The crystal is a seed plus indexes: full claims already live in REQUIREMENTS.md and enforcement detail in UNENFORCED.md, and repeating them doubled the block. Every settled anchor stays resident for the CONFRONT scan, without truncated claim text.",
	Assumptions:    []string{"A-finite-context-operators", "A-compaction-loses-working"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestConstitutionIsAnIndexNotACatalog"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      198,
})

var _ = Requirements.MustRegister("R-constitution-separates-plumbing", ontology.Requirement{
	ID:            "R-constitution-separates-plumbing",
	Topic:         "crystal",
	Why:           "Most settled requirements of hotam-spec-self guarantee the framework's own machinery rather than business claims the operator mediates, so they move to FRAMEWORK-INVARIANTS.md. This is presentation only: no status changes and nothing is dropped from REQUIREMENTS.md.",
	EnforcedBy:    []string{"TestFrameworkPartitionPreservesSettledObligationsAndExcludesDrafts"},
	ImplementedBy: []string{"internal/rules/crystal.go:Placement.IsIndexed"},
	CreatedAt:     "2026-07-02",
	SettledAt:     "2026-07-12",
})

var _ = Requirements.MustRegister("R-deterministic-generation", ontology.Requirement{
	ID:    "R-deterministic-generation",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "The Go generator (internal/generator, surfaced as `hotam gen-spec`) shall produce byte-stable LF utf-8 output with no timestamps or randomness — two runs over an unchanged graph yield identical bytes.",
		"ru": "Генератор на Go (internal/generator, команда `hotam gen-spec`) выдаёт побайтно устойчивый результат в utf-8 с переводами строк LF, без отметок времени и случайности: два запуска на неизменном графе дают одинаковые байты.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Determinism is what makes the anti-drift meta-test possible. Without it, regeneration would never equal the committed file. ENFORCED by TestGenerator_DoubleRegenerateIsIdentical (internal/generator/determinism_test.go), which rebuilds every generated doc (Requirements, Tensions, Open, Unenforced, Glossary, History, Decisions, Constitution, Entities, RepoMap, FrameworkInvariants, LiveState, Atoms*) twice and asserts byte-equality. The Go generators use sorted iteration (internal/loader/sort.go sortedCopy) and no time/random sources, so the output is a pure function of the graph.",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestGenerator_DoubleRegenerateIsIdentical"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/determinism_test.go", "internal/loader/sort.go"},
	DeclOrder:      4,
	ImplementedBy:  []string{"cmd/hotam/gen_spec.go:genSpecStaged"},
	VerifiedBy:     []string{"cmd/hotam/gen_spec_test.go:TestGenSpec_SecondRunChangesNothing"},
})

var _ = Requirements.MustRegister("R-drift-structurally-impossible", ontology.Requirement{
	ID:    "R-drift-structurally-impossible",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "The generated docs/gen/*.md shall equal the regeneration of the current graph, byte-for-byte.",
		"ru": "Созданные docs/gen/*.md побайтно равны тому, что получится из текущего графа заново.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The generated layer cannot be hand-edited without regeneration catching the drift. Identity holds for the same graph and the same date: today's date is an explicit input (`--today`), not read from the clock inside the generators.",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-engine-docs-fingerprint-current"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestGenerator_DoubleRegenerateIsIdentical", "check_gen_docs_current"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/determinism_test.go", "internal/loader/sort.go"},
	DeclOrder:      1,
	ImplementedBy:  []string{"cmd/hotam/gen_docs_current_wiring.go:checkGenDocsCurrent"},
	VerifiedBy:     []string{"cmd/hotam/gen_docs_current_test.go:TestGenDocsCurrent_HandEditAndStaleDocumentAreReported"},
})

var _ = Requirements.MustRegister("R-engine-docs-fingerprint-current", ontology.Requirement{
	ID:             "R-engine-docs-fingerprint-current",
	Claim:          "A domain's committed docs/gen/ENGINE-VERSION.md, if present, SHALL carry a stamped engine content fingerprint matching the current engine's own fingerprint (gate.EngineDocsFingerprint), so that a domain whose generated docs were produced by a different engine build is mechanically surfaced as stale.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by R-drift-structurally-impossible: check_gen_docs_current compares every committed document with what the running engine renders, so documents of another engine build show up as the documents that really differ. Decided 2026-12-25 under delegation DG-7 (delegations/DG-7.md). The stamp never worked where it was meant to: a consumer has no engine source, so no stamp was written there, while here every engine edit made the file stale without changing a document. — (was: Consumer-generated documentation can silently lag behind engine evolution: the engine changes in its own commits, the consumer's generated docs sit in a separate repository, and no mechanism told the consumer's resolver 'the engine that produced these docs is not the engine you have now.' This exact class of problem caused the W0.1 regression (task #369's engine upgrade retroactively broke domains in another repository with zero warning). Task #400 closes that gap: gate.EngineDocsFingerprint computes a deterministic sha256 content-hash over internal/generator, internal/ontology, internal/loader (the packages whose changes affect generated-doc shape/content) -- deliberately NOT a raw git commit SHA (too noisy, invalidates on every unrelated commit) NOR a manually-bumped version number (defaults to 'dev' for local builds). generator.BuildEngineVersionMD stamps the short 16-char fingerprint into every domain's docs/gen/ENGINE-VERSION.md on genSpec; check_engine_docs_fingerprint_current fires one violation when the stamped fingerprint disagrees with the current engine's own. ENFORCED by check_engine_docs_fingerprint_current (internal/invariants/engine_version_current.go): unconditional for every domain, honest no-op when the file is absent (same class as check_spec_md_current) or when the current engine's fingerprint cannot be computed (a consumer repo whose engine is a compiled binary without source). No opt-in trigger needed: this is NOT a new obligation riding an already-spent trigger, it is the same class of unconditional staleness check check_spec_md_current/check_domain_claude_md_current already are.)",
	Assumptions:    []string{"A-finite-context-operators", "A-compaction-loses-working"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-31",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      275,
})

var _ = Requirements.MustRegister("R-enforceability-kind-declared", ontology.Requirement{
	ID:            "R-enforceability-kind-declared",
	Topic:         "proof",
	Why:           "The enforcement-gradient P0 REFLECTION conflated two categories: requirements that could have a check_* but don't yet (real debt) and requirements that are fundamentally judgment calls no check_* could ever verify (permanent discipline). Without this distinction the debt metric never converges -- inherent-prose rules were counted as debt forever. Splitting the two makes the P0 REFLECTION an honest, closeable signal.",
	EnforcedBy:    []string{"check_enforceability_kind_known"},
	CreatedAt:     "2026-07-01",
	SettledAt:     "2026-07-01",
	ImplementedBy: []string{"internal/rules/requirement.go:Enforceability.IsKnown"},
})

var _ = Requirements.MustRegister("R-m-tag-format-valid", ontology.Requirement{
	ID:            "R-m-tag-format-valid",
	Topic:         "requirement",
	Why:           "The M-decision registry (DECISIONS.md) is read by tag, so a tag has one form.",
	Assumptions:   []string{"A-text-grounded-in-models"},
	EnforcedBy:    []string{"check_m_tag_valid_format"},
	CreatedAt:     "2026-06-30",
	SettledAt:     "2026-06-30",
	ImplementedBy: []string{"internal/rules/requirement.go:DecisionTag.HasForm"},
})

var _ = Requirements.MustRegister("R-no-hand-edit-graph", ontology.Requirement{
	ID:    "R-no-hand-edit-graph",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "A domain's graph.json shall be changed only by the engine's write commands; a change made past them shall be reported as soon as graph.lock or the Go requirement registry no longer matches it.",
		"ru": "graph.json домена меняют только команды записи движка; изменение в обход них обнаруживается, как только graph.lock или реестр требований на Go перестаёт с ним совпадать.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Graphs change only through `hotam apply-proposal`, `land` and the sync commands; direct edits are forbidden outside bootstrap. The checks cannot see an edit that also rewrites the lock, so the rule itself rests on discipline there.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestNoHandEditGraph_RealDomainLocksPinCurrentGraph", "check_graph_lock_pins_graph_json", "check_self_requirements_match_registry", "check_domain_requirements_match_registry"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/proposal/apply.go", "internal/loader/lock_real_domains_test.go", "internal/invariants/domain_structure.go"},
	DeclOrder:      171,
	ImplementedBy:  []string{"internal/proposal/apply.go:Apply"},
	VerifiedBy:     []string{"internal/loader/lock_real_domains_test.go:TestNoHandEditGraph_RealDomainLocksPinCurrentGraph"},
})

var _ = Requirements.MustRegister("R-no-observation-type", ontology.Requirement{
	ID:    "R-no-observation-type",
	Topic: "principles",
	ClaimTexts: ontology.LocalizedText{
		"en": "The ontology (internal/ontology) shall define no Observation or Evidence struct type anywhere -- Assumption remains the ontology's sole belief-carrying node type.",
		"ru": "В онтологии (internal/ontology) нет структур Observation и Evidence: единственный узел, который несёт убеждение, — Assumption.",
	},
	Owner:          "framework-reviewer",
	Status:         "SETTLED",
	Why:            "Assumption must remain the only belief-carrying node type. This is the mechanically checkable half of R-observation-evidence-scope, split out so it can be ENFORCED while the dialogue discipline stays unproven by code.",
	Assumptions:    []string{"A-most-knowledge-crystallizable"},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-observation-evidence-scope"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestNoObservationType"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology/assumption.go"},
	DeclOrder:      217,
})

var _ = Requirements.MustRegister("R-observation-evidence-scope", ontology.Requirement{
	ID:    "R-observation-evidence-scope",
	Topic: "principles",
	ClaimTexts: ontology.LocalizedText{
		"en": "Operator epistemics (observations, beliefs, reasoning) shall live in the working dialogue, crystallized into the substrate only on request.",
		"ru": "Познание оператора (наблюдения, убеждения, рассуждения) живёт в рабочем диалоге и кристаллизуется в субстрат только по просьбе.",
	},
	Owner:          "framework-reviewer",
	Status:         "SETTLED",
	Why:            "Resolver verdict 2026-07-02: think in the chat and write thoughts down on request. This rejects modeling belief drift as new node types. It is a fact about a conversation, not the graph, so no check can verify it.",
	Assumptions:    []string{"A-most-knowledge-crystallizable"},
	Relations:      []ontology.Relation{},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      63,
})

var _ = Requirements.MustRegister("R-parallel-mutating-agents-use-worktree", ontology.Requirement{
	ID:    "R-parallel-mutating-agents-use-worktree",
	Topic: "delegation",
	ClaimTexts: ontology.LocalizedText{
		"en": "Parallel agent invocations that mutate tracked repository files shall use git worktree isolation unless their target files are provably disjoint and no history-rewriting git operation is planned during their execution window.",
		"ru": "Параллельные агенты, которые меняют отслеживаемые файлы репозитория, работают в отдельных git worktree, если только не доказано, что их файлы не пересекаются и на время их работы не намечена операция git, переписывающая историю.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Two parallel agents shared one working tree and a history rewrite wiped one's uncommitted work. Isolate mutating agents, or guarantee no history rewrite while their work is uncommitted. No tooling enforces this.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-07-01",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      187,
})

var _ = Requirements.MustRegister("R-per-node-json-store", ontology.Requirement{
	ID:             "R-per-node-json-store",
	Claim:          "Each graph node (Requirement/Conflict/Assumption/...) shall be persisted in its own separate JSON file, with a schema validating each file on load, instead of living in the single graph.py.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by storage = the Python code itself. (a) Technically this is NOT R-rdf-store: no RDF triples, no SHACL shapes, no SPARQL — just one plain JSON file per node plus a load-time schema check. (b) It is rejected anyway because it violates the same underlying principle the RDF proposal violated: storage = the Python code itself. Per-node JSON would introduce a parallel source of truth (files that can drift from graph.py's build_graph()) and a schema layer duplicating the frozen-dataclass constructors — the exact anti-pattern criticized in SHACL (validation that re-states the check_* invariants / the constructors). The generated docs/gen/graph.json snapshot already gives any reader a machine-readable export, read-only, with the Python code remaining the single writer. (c) REVISIT WHEN either of two triggers appears: a SECOND legitimate writer of the graph emerges (something other than apply_proposal.py editing graph.py), OR a real non-Python consumer appears for which the generated export is insufficient and needs the store itself to be language-neutral. — (was: External product review proposed per-node JSON files as the primary store.)",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-10",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      270,
})

var _ = Requirements.MustRegister("R-prefer-tool-over-hand", ontology.Requirement{
	ID:    "R-prefer-tool-over-hand",
	Topic: "conduct",
	ClaimTexts: ontology.LocalizedText{
		"en": "The operator shall prefer a reusable tool over performing the same action by hand, with one-off acts permitted only for genuine bootstrap or single-occurrence events.",
		"ru": "Оператор предпочитает многократно используемый инструмент выполнению того же действия руками; разовые действия допустимы только при первом запуске или для действительно единичного случая.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "Today's third architectural principle. Cannot be algorithmically enforced (no AST detection of 'you did it by hand'); STRUCTURAL via prose discipline in the operator-prompt + a generated discipline doc. Use SETTLED (not DRAFT) — the principle is now in force; the structural enforcement is the prose.",
	Assumptions:    []string{"A-stakeholders-care"},
	Relations:      []ontology.Relation{},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      75,
})

var _ = Requirements.MustRegister("R-project-name-hotam-spec", ontology.Requirement{
	ID:    "R-project-name-hotam-spec",
	Topic: "principles",
	ClaimTexts: ontology.LocalizedText{
		"en": "The project shall be named Hotam-Spec: the Go module path is deliberately github.com/PHPCraftdream/HotamSpec, the self domain directory is domains/hotam-spec-self and the CLI is cmd/hotam.",
		"ru": "Проект называется Hotam-Spec: путь модуля Go намеренно github.com/PHPCraftdream/HotamSpec, каталог собственного домена — domains/hotam-spec-self, а CLI — cmd/hotam.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The name matches the repository and the user's chosen identity. The module path keeps PascalCase to match the real git remote; renaming it would reverse a deliberate choice. The test pins the module path and directory names; the display name in prose stays discipline.",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestProjectIdentityHotamSpec"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/selfspec/project_identity_test.go"},
	DeclOrder:      185,
})

var _ = Requirements.MustRegister("R-project-root-not-hardcoded", ontology.Requirement{
	ID:    "R-project-root-not-hardcoded",
	Topic: "domain",
	ClaimTexts: ontology.LocalizedText{
		"en": "paths.ProjectRoot() shall resolve the consumer's project root by a fixed priority: HOTAM_SPEC_PROJECT_ROOT, then the parent of HOTAM_SPEC_DOMAINS_ROOT, then markers found upward from the working directory; a directory without markers outside the framework checkout shall resolve to nothing.",
		"ru": "paths.ProjectRoot() находит корень проекта потребителя в постоянном порядке: HOTAM_SPEC_PROJECT_ROOT, затем родитель HOTAM_SPEC_DOMAINS_ROOT, затем метки, найденные вверх от рабочего каталога. Для каталога без меток вне копии фреймворка корня нет.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "An installed binary must not guess the consumer's files from its own source location. The one runtime.Caller fallback serves only a working directory inside the framework checkout.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestProjectRoot_R1_EnvProjectRootSet", "TestProjectRoot_R2_EnvDomainsRootParent", "TestProjectRoot_R3_MarkerInParentDir", "TestProjectRoot_R4_MarkerFileInCWD", "TestProjectRoot_Priority_R1BeatsR3", "TestProjectRoot_Priority_R2BeatsR3", "TestProjectRoot_Priority_NativeMarkerBeatsPyproject", "TestProjectRoot_NoMarkersOutsideRepoResolvesFalse"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-09",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/paths/project_root.go", "internal/paths/project_root_chain_test.go"},
	DeclOrder:      269,
})

var _ = Requirements.MustRegister("R-rdf-store", ontology.Requirement{
	ID:             "R-rdf-store",
	Claim:          "The tension graph shall be persisted in an RDF triplestore with SHACL shapes and SPARQL traversal.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by storage = the Python code itself. RDF adds a heavy parallel substrate over what frozen dataclasses + plain-function traversal already do; SHACL duplicates the check_* invariants; SPARQL is unnecessary at the in-memory graph sizes we serve.",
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
	DeclOrder:      102,
})

var _ = Requirements.MustRegister("R-run-speed-guarded", ontology.Requirement{
	ID:    "R-run-speed-guarded",
	Topic: "code",
	ClaimTexts: ontology.LocalizedText{
		"en": "Test-run duration shall not silently degrade: a self-calibrating guard (baseline = mean of the first 5 local runs * 1.2, stored per-machine off-git) fails the suite when a run exceeds the baseline.",
		"ru": "Время прогона тестов не растёт незаметно: самонастраивающийся сторож (база — среднее первых 5 локальных прогонов, умноженное на 1,2; хранится на каждой машине вне git) роняет набор, когда прогон превышает базу.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Resolver's verbatim need (2026-07-05): real speed must be guarded by code-law; machines differ so no hardcoded constant — first 5 runs calibrate, +20% headroom, per-machine gitignored file. Closes the speed-vs-verification tension (C-ec1ec532 in hotam-dev) with a mediating rule: speed cannot silently regress.",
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
	DeclOrder:      264,
	BlockedOn:      "blocked on a timing harness + per-machine baseline store (both absent)",
})

var _ = Requirements.MustRegister("R-sensorium-committed", ontology.Requirement{
	ID:             "R-sensorium-committed",
	Claim:          "The universal sensorium hooks (SessionStart/PostCompact gen_spec, UserPromptSubmit emit_cipher+claude_md_diff_watch+attention_hook, PreToolUse graph-guard, Stop context_producer) shall live in a committed project settings.json generated by a setup tool with commands portable via $CLAUDE_PROJECT_DIR, never only in the personal git-ignored settings.local.json.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — the Python hooks this described (SessionStart/PostCompact gen_spec, UserPromptSubmit emit_cipher+claude_md_diff_watch+attention_hook, Stop context_producer) ran spec/tools/*.py, which no longer exist; commit f61a574 removed them from the committed .claude/settings.json (now an empty object), and setup-hooks plus all four adapter tools are Planned-only in methodology.Tools. No successor requirement: the framework no longer ships a committed hook sensorium, and the generated crystal (LIVE-STATE pulse, R-three-cipher-pulse-structurally-injected) is the in-bounds way to start a fresh clone oriented. — (was: hooks that live only in the personal git-ignored settings.local.json leave a fresh clone with no pulse and no graph-guard; the generator was tools/setup_hooks.py.)",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-03",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      244,
})

var _ = Requirements.MustRegister("R-setup-claude-generates-settings", ontology.Requirement{
	ID:             "R-setup-claude-generates-settings",
	Claim:          "The file `.claude/settings.json` shall be generated by `spec/tools/setup_claude.py` deterministically; hand-edits are forbidden by a meta-test.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES the point-installer requirements (R-tool-setup-context-hook et al.): the envisioned single setup_claude.py that would generate settings was never built; the surgical, per-concern installers (setup_context_hook.py --patch-global and friends) won on the ground — configuration is applied one concern at a time, opt-in and user-run, not by one settings-generating entry point. — (was: Single source of truth: Python file generates the JSON; meta-test enforces equality. BUILD-TRIGGER: the prerequisite atomization (R-requirement-claim-is-atomic and R-check-method-is-atomic) has landed — without it, setup_claude.py easily slides back into compoundness.)",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      98,
})

var _ = Requirements.MustRegister("R-smoke-test", ontology.Requirement{
	ID:    "R-smoke-test",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "The test suite shall provide a fast end-to-end signal that the framework is healthy on the real domain graph -- load the graph, run every generator template, and regenerate docs without panicking or empty output.",
		"ru": "В наборе тестов есть быстрый сквозной сигнал, что фреймворк исправен на настоящем графе домена: загрузить граф, прогнать каждый шаблон генератора и пересоздать документы без паники и пустого вывода.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "After a change an agent needs one signal that the framework did not fall over on real data, without knowing the test layout. Several tests across packages carry it together; no single invariant gates it.",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestSmoke_EveryBuildTemplateOnRealDomainNoPanicNoEmpty"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/byteidentical_test.go", "internal/diagnose/integration_test.go"},
	DeclOrder:      25,
})

var _ = Requirements.MustRegister("R-speculative-aspects-frozen", ontology.Requirement{
	ID:    "R-speculative-aspects-frozen",
	Topic: "principles",
	ClaimTexts: ontology.LocalizedText{
		"en": "The Entity aspect, multi-domain federation, and sub-agent recursion machinery shall receive no inward development while frozen, unfreezing only when a real business domain demonstrates concrete need.",
		"ru": "Сущности, объединение нескольких доменов и рекурсия подагентов не развиваются, пока заморожены; размораживает их только настоящий бизнес-домен, который показал конкретную нужду.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "This machinery was built ahead of demand: speculative generality, frozen by the resolver 2026-07-02. A snapshot test fails on an inward edit until a resolver unfreezes it and updates the baseline. The open question stays in conflict C-8600b1b8; being able to transition it does not mean it is resolved.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestFrozenAspectsSnapshot"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/methodology/tools_data.go", "internal/ontology/entity.go", "internal/invariants/scope_process.go", "internal/selfspec/frozen_aspects_test.go", "internal/selfspec/testdata/frozen_aspects_baseline.json"},
	DeclOrder:      200,
})

var _ = Requirements.MustRegister("R-stale-substrate", ontology.Requirement{
	ID:            "R-stale-substrate",
	Topic:         "assumption",
	Why:           "A bad habit: an enforced rule keeps running after its premise has died. Surfacing it lets the resolver notice that the check may now guard a wrong rule.",
	Assumptions:   []string{"A-compaction-loses-working"},
	EnforcedBy:    []string{"TestReflectDeadAssumptionOnEnforcer_Fires"},
	CreatedAt:     "2026-06-30",
	SettledAt:     "2026-07-12",
	SourceRefs:    []string{"internal/diagnose/finding.go", "internal/diagnose/signal.go", "internal/diagnose/finding_test.go"},
	ImplementedBy: []string{"internal/rules/attention.go:Footing.IsStale"},
})

var _ = Requirements.MustRegister("R-tool-is-its-own-requirement", ontology.Requirement{
	ID:    "R-tool-is-its-own-requirement",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every tool in the methodology.Tools registry shall be projected into a tool-derived requirement R-tool-<command> that carries the tool's own claim text.",
		"ru": "Каждый инструмент реестра methodology.Tools отображается производным требованием R-tool-<command>, которое несёт собственный текст этого инструмента.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The registry entry is the declaration of the tool, so no second hand-kept list can drift from it, and removing the tool removes the requirement. Tool.Enforcer is documentary only and does not resolve to Go tests.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-setup-claude-generates-settings"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestScanToolRequirements_ProjectsEveryEntryToRequirement"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/tool_reqs.go", "internal/generator/frameworkinvariants.go", "internal/generator/tool_reqs_test.go"},
	DeclOrder:      149,
})

var _ = Requirements.MustRegister("R-two-altitude-ontology", ontology.Requirement{
	ID:    "R-two-altitude-ontology",
	Topic: "principles",
	ClaimTexts: ontology.LocalizedText{
		"en": "The methodology shall use ONE ontology at two altitudes: operator is to the methodology as actor is to the business (the methodology plane is the business plane applied reflexively).",
		"ru": "В методологии ОДНА онтология на двух высотах: оператор для методологии — то же, что действующее лицо для бизнеса (плоскость методологии — это плоскость бизнеса, применённая к самой себе).",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Realized in THIS meta-domain — Hotam-Spec modeling its own design IS the proof that one ontology serves both altitudes. D3 (decided by domain-user 2026-06-30): downgraded STRUCTURAL→PROSE — no structural enforcer exists; the claim is discipline, not check.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      12,
})

var _ = Requirements.MustRegister("R-wheel-build-atomic-verified", ontology.Requirement{
	ID:             "R-wheel-build-atomic-verified",
	Claim:          "A release artifact shall be produced by a single atomic build command that fuses population + build + a self-check refusing to emit an artifact whose shipped tool-member names do not match the source-of-truth tool set on disk.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — the requirement was written for the Python wheel: one build command with a self-check of the tool names inside the artifact. The engine is now built by `go build`, which fails on a missing command by itself, so nothing is left to require.",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-07-10",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      273,
})

var _ = Requirements.MustRegister("R-work-within-launch-dir", ontology.Requirement{
	ID:    "R-work-within-launch-dir",
	Topic: "domain",
	ClaimTexts: ontology.LocalizedText{
		"en": "A live operator, executing at runtime through shell commands or tool calls, shall confine all file mutations to its launch working directory -- never touching the host harness or global configuration unless the user explicitly requests otherwise; this live-conduct discipline is not statically checkable (no committed-code test can observe a runtime shell-out) and is enforced as honest PROSE.",
		"ru": "Работающий оператор, который действует командами оболочки или вызовами инструментов, меняет файлы только внутри каталога, из которого запущен, и никогда не трогает среду запуска и общие настройки, если пользователь явно не попросил об ином. Живое поведение нельзя проверить статически (никакой тест закоммиченного кода не видит команд во время работы), поэтому это честная PROSE.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Resolver verdict 2026-07-05: work strictly in the launch folder until the user asks otherwise; the host is not ours to patch, and its updates overwrite patches anyway. Runtime shell-outs are invisible to committed tests; the code half is checked by R-committed-code-no-home-writes.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-context-hook-piggybacks-cah-stamp"}, {Kind: "replaces", Target: "R-measure-context-size"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-07-05",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      257,
})

var _ = Requirements.MustRegister("R-m-tag-unique", ontology.Requirement{
	ID:            "R-m-tag-unique",
	Topic:         "requirement",
	Why:           "One M-decision maps to exactly one requirement.",
	Assumptions:   []string{"A-text-grounded-in-models"},
	Relations:     []ontology.Relation{{Kind: "refines", Target: "R-m-tag-format-valid"}},
	EnforcedBy:    []string{"check_m_tag_unique"},
	CreatedAt:     "2026-12-28",
	SettledAt:     "2026-12-28",
	ImplementedBy: []string{"internal/rules/requirement.go:DecisionTag.IsFree"},
})

var _ = Requirements.MustRegister("R-m-tag-only-on-open", ontology.Requirement{
	ID:            "R-m-tag-only-on-open",
	Topic:         "requirement",
	Why:           "The M-registry lists only decisions that are still open.",
	Assumptions:   []string{"A-text-grounded-in-models"},
	Relations:     []ontology.Relation{{Kind: "refines", Target: "R-m-tag-format-valid"}},
	EnforcedBy:    []string{"check_m_tag_open_only"},
	CreatedAt:     "2026-12-28",
	SettledAt:     "2026-12-28",
	ImplementedBy: []string{"internal/rules/requirement.go:DecisionTag.IsOnOpen"},
})
