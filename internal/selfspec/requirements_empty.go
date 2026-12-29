// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Empty Content and Well-Formedness.
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-empty-content-calm-banner", ontology.Requirement{
	ID:    "R-empty-content-calm-banner",
	Topic: "attention",
	ClaimTexts: ontology.LocalizedText{
		"en": "When the active domain has no content yet (empty graph), `hotam what-now` shall render a calm 'no content yet'-style signal, not an error.",
		"ru": "Пока в активном домене нет содержания (граф пуст), `hotam what-now` показывает спокойное «содержания пока нет», а не ошибку.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "An error on missing content scares off new adopters who have not filled in their domain yet. This holds for an empty graph.json; a missing graph.json still makes what-now return a read error, which is a known gap.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-empty-content-is-legitimate"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestEmptyContentCalmBanner"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"cmd/hotam/what_now.go", "internal/loader/loader.go"},
	DeclOrder:      108,
})

var _ = Requirements.MustRegister("R-empty-content-gen-notice", ontology.Requirement{
	ID:    "R-empty-content-gen-notice",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "When a domain with the consumer gen profile has no graph.json yet, `hotam gen-spec` shall succeed and write no file under docs/gen/ and no project framework/ file.",
		"ru": "Если у домена с профилем потребителя ещё нет graph.json, `hotam gen-spec` завершается успешно и не пишет ни одного файла в docs/gen/ и в общий каталог framework/.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Failing on missing content would block new adopters, and placeholder files for an unmodeled domain are output nobody asked for. A malformed graph.json still fails. The full profile still writes files that do not depend on domain content.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-empty-content-is-legitimate"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestGenSpec_MissingGraphWritesNothing"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"cmd/hotam/gen_spec.go", "internal/loader/loader.go", "internal/generator/common.go", "cmd/hotam/init_cmd.go"},
	DeclOrder:      109,
	ImplementedBy:  []string{"cmd/hotam/gen_spec.go:genSpecStaged"},
	VerifiedBy:     []string{"cmd/hotam/gen_spec_test.go:TestGenSpec_MissingGraphWritesNothing"},
})

var _ = Requirements.MustRegister("R-empty-content-is-legitimate", ontology.Requirement{
	ID:             "R-empty-content-is-legitimate",
	Claim:          "A freshly-cloned framework with no spec/content/graph.py shall be structurally well-formed; what_now renders a calm 'no content yet' banner and gen_spec emits the same notice.",
	Owner:          "domain-user",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES split into R-empty-content-wellformed + R-empty-content-calm-banner + R-empty-content-gen-notice (D2, decided by domain-user 2026-06-30) — (was: An empty content slot is honest, not a defect. Adopters can see the framework working before they have anything to model.)",
	Assumptions:    []string{"A-content-free-honest"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"test_what_now.py::test_main_empty_content_prints_calm_banner", "test_docs_gen.py::test_empty_graph_renders_no_content_notice"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      7,
})

var _ = Requirements.MustRegister("R-empty-content-wellformed", ontology.Requirement{
	ID:    "R-empty-content-wellformed",
	Topic: "domain",
	ClaimTexts: ontology.LocalizedText{
		"en": "A freshly-cloned framework with an empty graph shall pass all structural invariants: an empty graph is well-formed.",
		"ru": "Только что склонированный фреймворк с пустым графом проходит все структурные инварианты: пустой граф построен правильно.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "If an empty graph counted as malformed, the framework would punish adopters for having nothing to model yet.",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-empty-content-is-legitimate"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestEmptyContentWellFormed"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/loader/loader.go", "internal/invariants/all_violations.go"},
	DeclOrder:      107,
})

var _ = Requirements.MustRegister("R-open-states-question", ontology.Requirement{
	ID:             "R-open-states-question",
	Topic:          "requirement",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "An OPEN with no question is a hole no one can act on. The harness surfaces OPEN items by their question; emptiness defeats the point of marking the requirement open at all.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_open_has_question"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      8,
	ImplementedBy:  []string{"internal/rules/requirement.go:Question.IsStated"},
})

var _ = Requirements.MustRegister("R-uncrystallizable-automated", ontology.Requirement{
	ID:    "R-uncrystallizable-automated",
	Topic: "principles",
	ClaimTexts: ontology.LocalizedText{
		"en": "Detection of 'uncrystallizable knowledge = missing type' is human judgment: the operator records the candidate in the graph as an OPEN requirement (or a DRAFT), and the resolver decides whether to add the ontology type.",
		"ru": "Распознать, что «знание, которое не удаётся кристаллизовать, — это недостающий тип», может только человек: оператор записывает кандидата в граф требованием OPEN (или DRAFT), а resolver решает, добавлять ли тип в онтологию.",
	},
	Owner:          "framework-reviewer",
	Status:         "SETTLED",
	Why:            "Deciding to add an ontology type is the resolver's judgment, and automating it would violate R-ai-presents-not-decides. No check can enforce that judgment.",
	Assumptions:    []string{"A-most-knowledge-crystallizable"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/methodology/sections_data.go", "internal/generator/constitution.go"},
	DeclOrder:      67,
})

var _ = Requirements.MustRegister("R-uncrystallizable-is-missing-type", ontology.Requirement{
	ID:    "R-uncrystallizable-is-missing-type",
	Topic: "principles",
	ClaimTexts: ontology.LocalizedText{
		"en": "Knowledge an operator cannot crystallize as any existing node shall be RECORDED as a candidate missing ontology type for resolver review (not auto-acted).",
		"ru": "Знание, которое оператор не может выразить ни одним существующим узлом, ЗАПИСЫВАЕТСЯ как кандидат в недостающие типы онтологии и ждёт рассмотрения решающим (resolver); само по себе оно ни к чему не приводит.",
	},
	Owner:          "framework-reviewer",
	Status:         "SETTLED",
	Why:            "A gap in the ontology must not be lost: the operator records it and the resolver decides whether to add the type. Nothing detects such a gap automatically; a person notices it.",
	Assumptions:    []string{"A-most-knowledge-crystallizable"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      57,
})
