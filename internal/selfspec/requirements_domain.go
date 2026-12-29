// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Domain (directory shape, manifest, ownership).
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-director-agent-required-per-domain", ontology.Requirement{
	ID:    "R-director-agent-required-per-domain",
	Topic: "domain",
	ClaimTexts: ontology.LocalizedText{
		"en": "Once a domain has more than one agent, it shall have a `director` agent at `domains/<name>/agents/director/` as the entry point operator.",
		"ru": "Когда в домене больше одного агента, в нём есть агент `director` в `domains/<name>/agents/director/` — оператор, с которого начинают.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The director is the domain's acting facet (R-operator-acting-facet): it holds the crystal (CLAUDE.md), runs the boot sequence and is the single entry point for an orchestrator. Without it the domain has no defined operator. No check verifies this today.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	BlockedOn:      "blocked on agent scaffolding (create_agent, Planned): no domain has a second agent yet",
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      163,
})

var _ = Requirements.MustRegister("R-domain-declares-director", ontology.Requirement{
	ID:    "R-domain-declares-director",
	Topic: "domain",
	ClaimTexts: ontology.LocalizedText{
		"en": "Once a domain has more than one agent, the DIRECTOR its manifest names shall resolve to an agent directory at `domains/<name>/agents/<DIRECTOR>/`.",
		"ru": "Когда в домене больше одного агента, DIRECTOR из его манифеста указывает на существующий каталог агента `domains/<name>/agents/<DIRECTOR>/`.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A domain without a reachable director has no operator that can be loaded (R-agent-never-lost). No check verifies this today.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	BlockedOn:      "blocked on agent scaffolding (create_agent, Planned): no domain has a second agent yet",
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/invariants/domain_structure.go", "internal/loader/loader.go", "internal/methodology/tools_data.go"},
	DeclOrder:      156,
})

var _ = Requirements.MustRegister("R-domain-delegation-as-node", ontology.Requirement{
	ID:             "R-domain-delegation-as-node",
	Claim:          "A domain-delegation shall be recorded as a `Delegation` substrate node with fields parent_op, child_op, scope, border, returns_contract, crystal_path.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by R-delegation-is-a-file: resolver chose file-based delegations (delegations/DG-<n>.md, versioned in git) over a new Delegation graph-node type. Git history on committed files carries the audit trail; a dedicated dataclass is unnecessary overhead. — (was: Makes the delegation persistent and resolverable, unlike task-spawn ephemera. BUILD-TRIGGER: R-agent-is-a-directory through R-agent-imports-framework have landed (agents exist as directories) AND a first real delegation is performed.)",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      97,
})

var _ = Requirements.MustRegister("R-domain-delegation-persists", ontology.Requirement{
	ID:             "R-domain-delegation-persists",
	Claim:          "A domain-delegation shall persist as a directory + a substrate node (`Delegation`).",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by R-delegation-is-a-file: resolver chose file-based delegations (delegations/DG-<n>.md, versioned in git) over substrate-node persistence. The directory + tool mechanism replaces the envisioned Delegation node type. — (was: Distinct from task-spawn: domain-delegation is recorded in the graph and resolverable. BUILD-TRIGGER: the `Delegation` node type (R-domain-delegation-as-node) is built.)",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      92,
})

var _ = Requirements.MustRegister("R-domain-founded-in-wave-order", ontology.Requirement{
	ID:    "R-domain-founded-in-wave-order",
	Topic: "domain",
	ClaimTexts: ontology.LocalizedText{
		"en": "A new domain MUST be founded general before specific, in this order: purpose and terms, processes, object model, operations and policies, tests, requirements, assumptions and conflicts, generated documents; each step closes with `hotam gen-spec` before the next one opens.",
		"ru": "Новый домен закладывают от общего к частному, в таком порядке: назначение и термины, процессы, объектная модель, операции и политики, тесты, требования, допущения и конфликты, создаваемые документы. Каждый шаг завершается `hotam gen-spec`, и только потом открывается следующий.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Without a fixed order, artifacts and rules get built before the skeleton (purpose, processes) that anchors them, and then the graph and generated docs cannot answer basic questions about the domain. General comes before specific; models, operations and tests are authored by hand in spec/ before the Requirements that link to them. The generated overview (PIPELINE.md) is checked at each step, and the domain's original prose is compared against the graph right after the first step, not only at the end. No tool enforces the order: whoever founds a domain follows it by hand.",
	Assumptions:    nil,
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-domain-overview-projection"}},
	Enforcement:    "PROSE",
	EnforcedBy:     nil,
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-16",
	SettledAt:      "2026-07-16",
	SourceRefs:     []string{"internal/ontology/process.go", "internal/ontology/entity.go", "domains/hotam-spec-self/graph.json", "consumer-repo/domains/acme"},
	DeclOrder:      0,
	BlockedOn:      "feature:domain-founding-wave-sequencer",
})

var _ = Requirements.MustRegister("R-domain-has-docs-dir", ontology.Requirement{
	ID:    "R-domain-has-docs-dir",
	Topic: "domain",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every committed domain of this repository shall contain a docs/ directory.",
		"ru": "В каждом закоммиченном домене этого репозитория есть каталог docs/.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The docs/ wrapper separates generated output (docs/gen/) from hand-written domain material, such as notes and decision records, without a second top-level directory.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestDomainHasDocsDir_RealDomains"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      170,
})

var _ = Requirements.MustRegister("R-domain-has-manifest", ontology.Requirement{
	ID:    "R-domain-has-manifest",
	Topic: "domain",
	Owner: "framework-author",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every domain directory of the framework repository that holds a graph.json has a manifest.json that loads.",
		"ru": "В каждом каталоге домена репозитория фреймворка, где есть graph.json, есть и manifest.json, который загружается.",
	},
	Status:         "SETTLED",
	Why:            "The manifest is the identity of a domain for the DOMAIN-MAP block and for operators; what it must state is told by the rules that refine this one.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_domain_manifest_exists_and_importable", "check_project_parent_declared"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/invariants/domain_structure.go", "internal/loader/manifest.go"},
	DeclOrder:      155,
})

var _ = Requirements.MustRegister("R-domain-is-a-directory", ontology.Requirement{
	ID:    "R-domain-is-a-directory",
	Topic: "domain",
	ClaimTexts: ontology.LocalizedText{
		"en": "A business domain is represented as a directory at `domains/<name>/`.",
		"ru": "Бизнес-домен — это каталог `domains/<name>/`.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "It separates the shared framework code from per-business content, so a new business can be added without touching the framework. No check verifies the directory on disk today.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	BlockedOn:      "blocked on a check of the domain directory on disk; it does not exist yet",
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/loader/loader.go", "internal/generator/claudemd.go", "internal/invariants/domain_structure.go"},
	DeclOrder:      154,
})

var _ = Requirements.MustRegister("R-self-hosting-takes-the-consumer-path", ontology.Requirement{
	ID:    "R-self-hosting-takes-the-consumer-path",
	Topic: "domain",
	ClaimTexts: ontology.LocalizedText{
		"en": "The engine's own domain takes the path of a consumer domain: the same model gives both the same requirements, rule pages in every language and errors, and every place in the engine that treats its own domain differently is listed with the reason.",
		"ru": "Собственный домен движка идёт тем же путём, что и домен потребителя: одна и та же модель даёт обоим одинаковые требования, страницы правил на каждом языке и ошибки, а каждое место движка, где со своим доменом поступают иначе, перечислено с причиной.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A privilege of the engine's own domain hides from its authors what a consumer meets. gen-spec used to add new atoms by itself here and refuse them to a consumer, and gaps did not show unsynced atoms here.",
	Enforcement:    "ENFORCED",
	Enforceability: "ENFORCEABLE",
	CreatedAt:      "2026-12-29",
	SettledAt:      "2026-12-29",
	SourceRefs:     []string{"internal/selfcheck/self_hosting_branches_test.go"},
	ImplementedBy:  []string{"cmd/hotam/gen_spec_atoms.go:projectAtoms", "cmd/hotam/gaps.go:withUnsyncedAtoms"},
	VerifiedBy:     []string{"internal/selfspec/self_hosting_parity_test.go:TestSelfHostingGivesWhatAConsumerGets", "internal/selfcheck/self_hosting_branches_test.go:TestSelfHostingBranchesHaveAReason", "cmd/hotam/gen_spec_selfhost_atoms_test.go:TestSelfHostingUnsyncedAtom"},
})

var _ = Requirements.MustRegister("R-domain-map-generated", ontology.Requirement{
	ID:    "R-domain-map-generated",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "The root `CLAUDE.md` shall contain a DOMAIN-MAP block listing every `domains/<name>/` with id, description, goals, director, path and three counts: accepted requirements, enforced ones and self-executing atoms.",
		"ru": "В корневом `CLAUDE.md` есть блок DOMAIN-MAP: он перечисляет каждый `domains/<name>/` с id, описанием, целями, директором, путём и тремя числами: принятых требований, обеспеченных и самоисполняемых атомов.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The operator must be able to discover every domain without reading each graph, and generation keeps the block from drifting from the directory layout. The counts are apart because one number called atoms used to stand for all accepted requirements and overstated how much of a specification executes itself.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestRenderDomainMapBlock_KnownDomainCarriesAllSixFields"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/claudemd.go", "internal/generator/claudemd_sentinel.go"},
	DeclOrder:      162,
})

var _ = Requirements.MustRegister("R-domain-map-shows-pulse", ontology.Requirement{
	ID:    "R-domain-map-shows-pulse",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "The root CLAUDE.md DOMAIN-MAP block shall carry, for every domain, an 'open actions' line stating that domain's open-action count and top action.",
		"ru": "Блок DOMAIN-MAP корневого CLAUDE.md для каждого домена содержит строку об открытых действиях: сколько их и какое верхнее.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A summary that diagnoses only the pinned domain hides open conflicts in the other domains, so 'every contradiction is visible' would be false for the repository as a whole. Generating the line keeps it in step with real graph state.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestRenderDomainMapBlock_EntryCarriesOpenActionsPulse"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-03",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      235,
})

var _ = Requirements.MustRegister("R-domain-overview-projection", ontology.Requirement{
	ID:    "R-domain-overview-projection",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every stage and concept of a domain's source prose shall be visible in that domain's generated overview, PIPELINE.md.",
		"ru": "Каждый этап и каждое понятие исходного текста домена видны в его созданном обзоре PIPELINE.md.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Generating a document does not prove completeness: it has to be compared with the original prose. The generator exists, and the verbatim stage names are proven by R-pipeline-stage-names-verbatim; no check reads the source prose.",
	Assumptions:    nil,
	Relations:      nil,
	Enforcement:    "PROSE",
	EnforcedBy:     nil,
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-15",
	SettledAt:      "2026-07-15",
	SourceRefs:     []string{"internal/ontology/process.go", "domains/hotam-spec-self/graph.json"},
	DeclOrder:      0,
	BlockedOn:      "blocked on a check that compares PIPELINE.md with the domain's source prose; it does not exist yet",
})

var _ = Requirements.MustRegister("R-domain-owns-claude-md", ontology.Requirement{
	ID:             "R-domain-owns-claude-md",
	Claim:          "Each `domains/<name>/CLAUDE.md` is the domain-scoped operator-prompt, generated by `gen_spec.py`.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES R-claude-md-consolidates-when-single-agent. The unconditional claim 'each domains/<name>/CLAUDE.md is the domain-scoped operator-prompt' no longer holds: domains/hotam-spec-self/CLAUDE.md was deleted in the P22.C consolidation (task #101) and gen_spec.py now generates exactly one CLAUDE.md at repo root containing the domain content inline. Per-domain CLAUDE.md files return only when a second domain makes a shared root file overloaded. — (was: The CLAUDE.md is the director-operator's crystallized substrate (R-operator-crystal-is-claude-md). For a domain director this means the three-cipher pulse, top action, and debt figures must be domain-local, not framework-global. Generation by gen_spec.py prevents hand-written drift (R-drift-structurally-impossible). ENFORCED in P17 by test_domain_claude_md_has_all_5_blocks.)",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"test_domain_claude_md_has_all_5_blocks"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      160,
})

var _ = Requirements.MustRegister("R-domain-owns-docs-gen", ontology.Requirement{
	ID:    "R-domain-owns-docs-gen",
	Topic: "domain",
	ClaimTexts: ontology.LocalizedText{
		"en": "Each `domains/<name>/docs/gen/` shall hold no file that the generator does not write for that domain's graph.",
		"ru": "В `domains/<name>/docs/gen/` нет ни одного файла, который генератор не пишет для графа этого домена.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Generated docs are the human-readable shadow of the graph (R-deterministic-generation). Keeping them inside the domain directory ensures each operator's boot reads only its own documents, not a mixed-domain dump.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestDomainOwnsDocsGen_NoForeignOrOrphanFiles"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      158,
})

var _ = Requirements.MustRegister("R-domain-owns-graph-py", ontology.Requirement{
	ID:    "R-domain-owns-graph-py",
	Topic: "domain",
	ClaimTexts: ontology.LocalizedText{
		"en": "Each `domains/<name>/` owns its own graph store (`graph.json`) defining its requirement/conflict/assumption graph, loaded and written via the shared loader.",
		"ru": "У каждого `domains/<name>/` своё хранилище графа (`graph.json`) с требованиями, конфликтами и допущениями; загружает и записывает его общий загрузчик.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "It isolates each domain's requirement graph from the others: a requirement is either local or a shared framework node, and cross-domain references are forbidden. The '-graph-py' suffix in the ID is historical; the store is graph.json. No check verifies the file on disk today.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-per-node-json-store"}, {Kind: "replaces", Target: "R-rdf-store"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	BlockedOn:      "blocked on a check of the domain directory on disk; it does not exist yet",
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/loader/loader.go", "cmd/hotam/common.go"},
	DeclOrder:      157,
})

var _ = Requirements.MustRegister("R-domain-owns-tools-and-agents", ontology.Requirement{
	ID:    "R-domain-owns-tools-and-agents",
	Topic: "domain",
	ClaimTexts: ontology.LocalizedText{
		"en": "Each `domains/<name>/` shall materialize a `tools/` directory (private tools) and an `agents/` directory (sub-operators) only when a real sub-tool or sub-agent is actually created — not eagerly scaffolded; a domain with no sub-tools/sub-agents yet correctly carries neither directory.",
		"ru": "В `domains/<name>/` каталоги `tools/` (личные инструменты) и `agents/` (подоператоры) появляются, только когда действительно создан инструмент или подагент, а не заготавливаются заранее; домен без них правильно не имеет ни того, ни другого каталога.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Private tools and sub-operators must not pollute the shared framework body, but empty scaffolded directories describe nothing, so their absence is the correct state. The check fires only on an agents/ directory without a real sub-agent (a subdirectory with its own CLAUDE.md) or a tools/ directory without a real file (dotfiles do not count).",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_domain_dirs_lazy_materialized"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/invariants/domain_structure.go", "internal/methodology/tools_data.go", "internal/invariants/domain_lazy_dirs.go"},
	DeclOrder:      159,
})

var _ = Requirements.MustRegister("R-domain-self-hosting-flag", ontology.Requirement{
	ID:            "R-domain-self-hosting-flag",
	Topic:         "domain",
	Why:           "Some checks cover the framework's own domain, agent and tool plumbing and make sense only for a domain that models the framework itself. Without the self_hosting flag in manifest.json (default false) they would fire as false violations against business domains.",
	Assumptions:   []string{"A-bootstrap-self-applies"},
	EnforcedBy:    []string{"TestFrameworkScopedInvariantsRunOnlyWhenSelfHosting"},
	CreatedAt:     "2026-07-03",
	SettledAt:     "2026-07-12",
	SourceRefs:    []string{"internal/loader/loader.go", "internal/invariants/all_violations.go", "internal/ontology/graph.go"},
	ImplementedBy: []string{"internal/rules/domain.go:Jurisdiction.IsInForce"},
})

var _ = Requirements.MustRegister("R-domain-manifest-states-purpose", ontology.Requirement{
	ID:            "R-domain-manifest-states-purpose",
	Topic:         "domain",
	Why:           "Without a purpose a reader sees only a directory name.",
	Relations:     []ontology.Relation{{Kind: "refines", Target: "R-domain-has-manifest"}},
	EnforcedBy:    []string{"check_domain_manifest_description_nonempty"},
	CreatedAt:     "2026-12-28",
	SettledAt:     "2026-12-28",
	ImplementedBy: []string{"internal/rules/record.go:Introduction.HasPurpose"},
})

var _ = Requirements.MustRegister("R-domain-manifest-states-a-goal", ontology.Requirement{
	ID:            "R-domain-manifest-states-a-goal",
	Topic:         "domain",
	Why:           "A domain without declared goals has no visible intent.",
	Relations:     []ontology.Relation{{Kind: "refines", Target: "R-domain-has-manifest"}},
	EnforcedBy:    []string{"check_domain_manifest_goals_nonempty"},
	CreatedAt:     "2026-12-28",
	SettledAt:     "2026-12-28",
	ImplementedBy: []string{"internal/rules/record.go:Introduction.HasGoal"},
})

var _ = Requirements.MustRegister("R-domain-manifest-names-its-director", ontology.Requirement{
	ID:            "R-domain-manifest-names-its-director",
	Topic:         "domain",
	Why:           "Without a director nobody answers for the domain.",
	Relations:     []ontology.Relation{{Kind: "refines", Target: "R-domain-has-manifest"}},
	EnforcedBy:    []string{"check_domain_manifest_director_nonempty"},
	CreatedAt:     "2026-12-28",
	SettledAt:     "2026-12-28",
	ImplementedBy: []string{"internal/rules/record.go:Introduction.HasDirector"},
})

var _ = Requirements.MustRegister("R-pipeline-stage-names-verbatim", ontology.Requirement{
	ID:    "R-pipeline-stage-names-verbatim",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "`hotam gen-spec` shall show each Process step in PIPELINE.md under the name its author gave it, with a code identifier only as an annotation beside it.",
		"ru": "`hotam gen-spec` показывает каждый шаг процесса в PIPELINE.md под тем именем, которое дал автор, а идентификатор из кода — только пометкой рядом.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The overview must speak the domain's language, not the code's.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-domain-overview-projection"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildPipeline_ByteIdenticalToFixture"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-12-28",
	SettledAt:      "2026-12-28",
	SourceRefs:     []string{"internal/generator/pipeline.go"},
	DeclOrder:      276,
})
