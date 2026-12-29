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
	ID:    "R-committed-code-no-home-writes",
	Topic: "code",
	ClaimTexts: ontology.LocalizedText{
		"en": "Committed framework Go source (internal/*, cmd/hotam/*) shall never reference the host home directory together with a filesystem-write call.",
		"ru": "В закоммиченном исходном коде фреймворка (internal/*, cmd/hotam/*) домашний каталог машины никогда не встречается вместе с вызовом записи в файловую систему.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The framework is a guest on the host: it lives strictly inside the repository it was launched in, and everything outside is untouched unless the user explicitly asks (resolver verdict 2026-07-05). The test is narrow: it flags a non-test function under internal/ or cmd/hotam/ that both refers to the home directory and calls a listed write function. It does not cover os.OpenFile, os/user, or what a live agent does at runtime (R-work-within-launch-dir).",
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
	ID:    "R-content-free-no-business-data",
	Topic: "principles",
	ClaimTexts: ontology.LocalizedText{
		"en": "The framework shall ship no business data: outside the content-intake code, no string of its Go source (internal/*, cmd/hotam/*) names an axis or a stakeholder of a domain.",
		"ru": "Фреймворк не поставляет бизнес-данных: вне кода приёма содержания ни одна строка его исходников на Go (internal/*, cmd/hotam/*) не называет ось или заинтересованную сторону какого-либо домена.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Business data in framework packages would couple them to one domain and break content-free neutrality; requirements, axes and stakeholders belong in per-domain graphs.",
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
	ID:    "R-content-free-no-examples",
	Topic: "principles",
	ClaimTexts: ontology.LocalizedText{
		"en": "The framework shall not include illustrative example graph content in its source modules, keeping worked examples in domain graph.json files that are the user's own content.",
		"ru": "В исходных модулях фреймворка нет показательного содержания графа; разобранные примеры живут в graph.json доменов и принадлежат пользователю.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Example data in source drifts from the user's real content and misleads adopters into thinking it is real.",
	Assumptions:    []string{},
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
	ID:    "R-content-free-no-seed-graph",
	Topic: "principles",
	ClaimTexts: ontology.LocalizedText{
		"en": "The framework shall not embed a seed graph: LoadGraph (internal/loader) discovers the user's graph by convention from domains/<name>/graph.json.",
		"ru": "Во фреймворк не встроен начальный граф: LoadGraph (internal/loader) находит граф пользователя по соглашению, в domains/<name>/graph.json.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A baked-in seed graph forces every adopter to delete example data before starting and risks silent merge conflicts.",
	Assumptions:    []string{},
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
	ID:    "R-content-layout-evolution",
	Topic: "principles",
	ClaimTexts: ontology.LocalizedText{
		"en": "Domain content shall live in per-domain directories under domains/<name>/graph.json, with multi-domain federation implemented via the domains/ layout.",
		"ru": "Содержание доменов лежит в отдельных каталогах, domains/<name>/graph.json, и объединение нескольких доменов построено на этой раскладке domains/.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A directory per domain, each owning its own graph.json, settles the 'one file or split' question and lets several domains coexist (decided 2026-06-30). No check verifies the layout on disk today.",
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
	ID:    "R-core-imports-stdlib-or-hotam-spec-only",
	Topic: "code",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every import in the core Go packages (internal/*, cmd/hotam/*) shall resolve to the Go standard library or the hotam module itself -- no third-party backend/runtime dependency.",
		"ru": "Каждый импорт в основных пакетах Go (internal/*, cmd/hotam/*) ведёт в стандартную библиотеку Go или в сам модуль hotam: сторонних зависимостей нет.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "This is the mechanically checkable half of backend neutrality 'by construction' (R-backend-scope): with no third-party imports, no backend dependency can creep into the core unnoticed.",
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
	ID:    "R-core-periphery-import-ratchet",
	Topic: "code",
	ClaimTexts: ontology.LocalizedText{
		"en": "A core module (ontology / graph / proposal / invariant layer) shall never import a periphery module (attention, reflection, generator-internal) -- the core/periphery dependency arrow points one way only.",
		"ru": "Модуль ядра (онтология, граф, предложения, слой инвариантов) никогда не импортирует модуль периферии (внимание, рефлексия, внутренности генератора): зависимость между ядром и периферией направлена только в одну сторону.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The dependency arrow must also point one way inside the module, so the core never depends on its consumers. It complements R-core-imports-stdlib-or-hotam-spec-only, which guards imports from outside the module.",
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
	ID:    "R-framework-owned-by-no-agent",
	Topic: "principles",
	ClaimTexts: ontology.LocalizedText{
		"en": "The framework body (`internal/` package tree) shall be owned by no single agent -- it is shared infrastructure any agent's code may import.",
		"ru": "Телом фреймворка (деревом пакетов `internal/`) не владеет ни один агент: это общая инфраструктура, которую может импортировать код любого агента.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The framework body is shared infrastructure. This is an ownership convention that no check can verify.",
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
	ID:    "R-framework-shared-docs-generated",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "The framework shall generate thinking/*.md and tools/*.md from the methodology section registry and tool registry.",
		"ru": "Фреймворк создаёт thinking/*.md и tools/*.md из реестра разделов методологии и реестра инструментов.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Shared docs are the single reference for framework thinking and tools; generating them from the registries keeps them from drifting from the code.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildThinkingDocsCountMatchesSections", "TestBuildThinkingDocsSemanticCompleteness", "TestBuildToolDocsSemanticCompleteness"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/thinkingdocs.go", "internal/generator/tooldocs.go", "cmd/hotam/gen_spec.go"},
	DeclOrder:      165,
})

var _ = Requirements.MustRegister("R-framework-suite-domain-independent", ontology.Requirement{
	ID:    "R-framework-suite-domain-independent",
	Topic: "code",
	ClaimTexts: ontology.LocalizedText{
		"en": "The framework test subset shall pass green under ANY active domain, or none, independent of which business domain is pinned.",
		"ru": "Тесты фреймворка проходят при ЛЮБОМ активном домене и без него: они не зависят от того, какой бизнес-домен выбран.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Business must always be able to assume the framework works; being working is the framework's own responsibility, so it must prove its health without depending on any business domain's content. Not implemented: the suite has no framework/domain partition and no re-run under a foreign domain pin.",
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
	ID:    "R-framework-suite-tiered",
	Topic: "code",
	ClaimTexts: ontology.LocalizedText{
		"en": "The test suite shall partition every collected test into exactly one of two responsibility tiers -- 'framework' (exercising internal/ mechanics) or 'domain' (asserting concrete self-domain content) -- so the framework tier is a separately selectable, self-contained subset.",
		"ru": "Каждый тест относится ровно к одному из двух уровней ответственности: «фреймворк» (механика internal/) или «домен» (конкретное содержание собственного домена). Поэтому уровень фреймворка можно выбрать отдельно, и он самодостаточен.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The framework's own tests must be runnable first and separately, which needs them to be a named, selectable subset; tests that assume self-domain content fail under another active domain. Not implemented: there is no tier partition.",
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
	ID:    "R-initiator-supplies-domain-content",
	Topic: "principles",
	ClaimTexts: ontology.LocalizedText{
		"en": "An agent shall receive its domain content from its initiator at boot and crystallize it into the domain code-spec (graph.json).",
		"ru": "Агент получает содержание домена от своего инициатора при запуске и кристаллизует его в спецификацию-код домена (graph.json).",
	},
	Owner:          "domain-user",
	Status:         "SETTLED",
	Why:            "It resolves the tension between a content-free framework and an agent that is never lost: the initiator (a human or calling process) supplies domain content at boot, and the agent records it in the graph through the proposal pipeline instead of inventing it. Resolver decision 2026-07-02. No check can verify what was supplied at boot.",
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
