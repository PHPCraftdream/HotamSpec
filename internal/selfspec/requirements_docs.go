// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Generated Docs and Glossary.
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-doc-names-reader", ontology.Requirement{
	ID:    "R-doc-names-reader",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every generated doc shall name its reader as an existing Stakeholder id in its header.",
		"ru": "Каждый созданный документ называет в шапке своего читателя — id существующей заинтересованной стороны.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A generated doc with no named reader has nobody accountable for reading it, so drift between the doc and what its audience needs goes unnoticed. All domains share one hardcoded role-to-stakeholder binding (there is no per-domain manifest field), and no check verifies that the named reader is a declared Stakeholder.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-anchor-everything"}, {Kind: "refines", Target: "R-drift-structurally-impossible"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	BlockedOn:      "blocked on declared document-reader bindings and a check of them; neither exists yet",
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/common.go", "internal/invariants/dangling.go"},
	DeclOrder:      209,
})

var _ = Requirements.MustRegister("R-docs-generated-from-requirements", ontology.Requirement{
	ID:    "R-docs-generated-from-requirements",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "Per-topic narrative files (atoms-operator.md, atoms-substrate.md, atoms-discipline.md, atoms-check.md) shall be generated from SETTLED requirements grouped by topic, written into the active domain's docs/gen/ by the generator.",
		"ru": "Тематические файлы (atoms-operator.md, atoms-substrate.md, atoms-discipline.md, atoms-check.md) генератор создаёт из утверждённых требований, сгруппированных по теме, и пишет в docs/gen/ активного домена.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Topic-grouped narrative docs let a reader learn a domain subject by subject, and generating them from SETTLED requirements keeps them from drifting away from the graph.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildAtoms_GroupsSettledByTopicAndRendersNonEmpty"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/atoms.go", "cmd/hotam/gen_spec.go"},
	DeclOrder:      77,
})

var _ = Requirements.MustRegister("R-entities-md-generated", ontology.Requirement{
	ID:    "R-entities-md-generated",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "domains/<name>/docs/gen/ENTITIES.md shall be generated from the domain's graph by gen-spec, listing every EntityType with its lifecycle Mermaid diagram, fields, covering check_entity_* invariants, and instances.",
		"ru": "domains/<name>/docs/gen/ENTITIES.md создаёт gen-spec из графа домена: в нём каждый EntityType с диаграммой жизненного цикла Mermaid, полями, относящимися к нему проверками check_entity_* и экземплярами.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "ENTITIES.md is the domain's registry of entity types; generating it deterministically from the graph keeps it from drifting. Byte-identical regeneration tests exist, but no check reads ENTITIES.md from disk to confirm it lists every type.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	BlockedOn:      "blocked on a check that reads the generated ENTITIES.md from disk; it does not exist yet",
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/entities.go", "cmd/hotam/gen_spec.go"},
	DeclOrder:      174,
})

var _ = Requirements.MustRegister("R-glossary-drift-stable", ontology.Requirement{
	ID:    "R-glossary-drift-stable",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "The committed framework/GLOSSARY.md shall equal the regeneration of the current vocabulary byte-for-byte.",
		"ru": "Закоммиченный framework/GLOSSARY.md побайтно равен тому, что получится из текущего словаря заново.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The glossary needs the same anti-drift discipline as other generated text (R-drift-structurally-impossible). check_gen_docs_current compares the committed page itself.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-glossary-sync-test"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildGlossary_ByteIdenticalToFixture", "check_gen_docs_current"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      115,
})

var _ = Requirements.MustRegister("R-glossary-generated", ontology.Requirement{
	ID:    "R-glossary-generated",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "A controlled vocabulary of methodology terms shall be generated as the project-shared framework/GLOSSARY.md.",
		"ru": "Контролируемый словарь терминов методологии создаётся как общий для проекта файл framework/GLOSSARY.md.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Without a generated glossary, terminology drift is invisible.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-glossary-sync-test"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildGlossary_ByteIdenticalToFixture"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      112,
})

var _ = Requirements.MustRegister("R-glossary-sync-fails-dead", ontology.Requirement{
	ID:    "R-glossary-sync-fails-dead",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "The glossary sync test shall fail when a defined vocabulary term is not used anywhere in the framework.",
		"ru": "Тест согласованности словаря падает, когда определённый в словаре термин нигде во фреймворке не используется.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Dead terms accumulate noise and mislead operators.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-glossary-sync-test"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestAuditGlossarySync_FlagsDeadTerms", "TestGlossarySync_RealRepository"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/glossary_sync.go", "internal/generator/glossary_terms_data.go"},
	DeclOrder:      113,
})

var _ = Requirements.MustRegister("R-glossary-sync-fails-unused", ontology.Requirement{
	ID:    "R-glossary-sync-fails-unused",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "The glossary sync test shall fail when a section-anchor token used in the framework is absent from the glossary.",
		"ru": "Тест согласованности словаря падает, когда использованного во фреймворке якоря раздела нет в словаре.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "An undefined section anchor is an unresolved reference that breaks speak-by-reference.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-glossary-sync-test"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestAuditGlossarySync_FlagsUndefinedRefs", "TestGlossarySync_RealRepository"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/glossary_sync.go", "internal/generator/glossary_terms_data.go"},
	DeclOrder:      114,
})

var _ = Requirements.MustRegister("R-glossary-sync-test", ontology.Requirement{
	ID:             "R-glossary-sync-test",
	Claim:          "A controlled vocabulary of methodology terms shall be generated under docs/gen/GLOSSARY.md, with a sync test that fails on undefined or unused terms.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES split into R-glossary-generated + R-glossary-sync-fails-dead + R-glossary-sync-fails-unused + R-glossary-drift-stable (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-glossary-generated + R-glossary-sync-fails-dead + R-glossary-sync-fails-unused + R-glossary-drift-stable (wave 2, decided by framework-author 2026-06-30) — (was: Terminology drift is its own kind of invisibility — 'axis' / 'dimension', 'resolver' / 'owner', 'conflict' / 'tension' will fragment without it. Now ENFORCED: test_glossary_sync.py fires on any dead vocab or invented §-token, and test_docs_gen.py::test_glossary_md_up_to_date keeps GLOSSARY.md byte-stable.))",
	Assumptions:    []string{"A-text-grounded-in-models", "A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"test_glossary_sync.py", "test_docs_gen.py::test_glossary_md_up_to_date"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      23,
})

var _ = Requirements.MustRegister("R-repo-map-generated", ontology.Requirement{
	ID:             "R-repo-map-generated",
	Claim:          "CLAUDE.md shall contain a REPO-MAP block listing every spec/src/hotam_spec/*.py, spec/tools/*.py, docs/gen/*.md, and spec/content/*.py with a one-line role from its module docstring or front matter.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES: REPO-MAP offloaded to docs/gen/REPO-MAP.md — duplicated EMBEDDED-TOOLS and bloated crystal — (was: The operator needs a map of the substrate to navigate without grep. Hand-written file lists in CLAUDE.md drift from reality (the 'Files (layers)' section already has). Generating the map from the filesystem + module docstrings makes drift structurally impossible (new file without map entry = red test) and removes a hand-written section from CLAUDE.md. Realizes R-repo-map-generated as the next layer of substrate-generates-operator.)",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"test_repo_map_complete"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      151,
})

var _ = Requirements.MustRegister("R-shared-thinking-doc-from-canon-sections", ontology.Requirement{
	ID:    "R-shared-thinking-doc-from-canon-sections",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "Each docs/gen/thinking/<topic-slug>.md shall be rendered from its methodology.Sections entry (Canon, Narrative, Why), never hand-written.",
		"ru": "Каждый docs/gen/thinking/<topic-slug>.md создаётся из своей записи methodology.Sections (Canon, Narrative, Why) и никогда не пишется руками.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The section registry (internal/methodology/sections_data.go) is the one source for each thinking topic, and every invariant points into it by type, so the page cannot drift from what the checks cite (R-drift-structurally-impossible).",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildThinkingDocsSemanticCompleteness"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      167,
})

var _ = Requirements.MustRegister("R-shared-tool-doc-from-docstring-and-help", ontology.Requirement{
	ID:    "R-shared-tool-doc-from-docstring-and-help",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "Each framework/tools/<command>.md shall be a pure function of that tool's methodology.Tool registry entry (Command/Canon/Purpose/Status), generated wholesale with no hand-written content.",
		"ru": "Каждый framework/tools/<command>.md целиком определяется записью этого инструмента в реестре methodology.Tool (Command, Canon, Purpose, Status) и создаётся полностью, без написанного руками содержания.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A tool doc that diverges from the tool's real declaration misleads operators, which is worse than no doc. Regenerating each file wholesale from its registry entry leaves no hand-written part that could diverge.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildToolDocsSemanticCompleteness"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/tooldocs.go", "internal/generator/thinkingdocs_tooldocs_test.go", "cmd/hotam/gen_spec.go"},
	DeclOrder:      166,
})

var _ = Requirements.MustRegister("R-tools-registry-generated", ontology.Requirement{
	ID:    "R-tools-registry-generated",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "The list of available tools shall be generated from a single methodology.Tools registry (internal/methodology), never hand-maintained in prose -- each tool carries its Canon section, purpose, and Implemented/Planned status, and the EMBEDDED-TOOLS block of CLAUDE.md is rendered from it.",
		"ru": "Список доступных инструментов создаётся из единого реестра methodology.Tools (internal/methodology) и никогда не ведётся руками в тексте: у каждого инструмента есть раздел Canon, назначение и статус Implemented или Planned, и блок EMBEDDED-TOOLS в CLAUDE.md создаётся из этого реестра.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A hand-maintained tool list drifts from the real tool set. With one registry as the source, a tool missing from the registry is missing from the reference, which makes the gap visible.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestRenderEmbeddedToolsBlock_IsPureRegistryProjection"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/methodology/tools_data.go", "internal/generator/tool_reqs.go", "internal/generator/claudemd.go"},
	DeclOrder:      94,
})
