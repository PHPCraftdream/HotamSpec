// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Reflection and Self-Diagnosis.
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-confront-includes-aspirations", ontology.Requirement{
	ID:    "R-confront-includes-aspirations",
	Topic: "assumption",
	ClaimTexts: ontology.LocalizedText{
		"en": "At the CONFRONT step the operator shall check every change not only against SETTLED rules but also against the graph's goals, IMPLEMENTS aspirations and values, surfacing any contradiction before writing.",
		"ru": "На шаге CONFRONT оператор сверяет каждое изменение не только с правилами SETTLED, но и с целями графа, стремлениями IMPLEMENTS и ценностями, и сообщает о любом противоречии до записи.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "An aspiration stays alive only if it is checked at the moment of each change; a calendar timer cannot measure that (resolver verdict 2026-07-05). The lexical confront tool cannot see a contradiction with values, so this is the operator's own discipline.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-07-05",
	SettledAt:      "2026-07-05",
	SourceRefs:     []string{},
	DeclOrder:      265,
})

var _ = Requirements.MustRegister("R-reflection-predicates-first-class", ontology.Requirement{
	ID:    "R-reflection-predicates-first-class",
	Topic: "attention",
	ClaimTexts: ontology.LocalizedText{
		"en": "The operator's self-diagnosis conditions shall be named, graph-only predicate functions composed by diagnose.AllFindings in one fixed order.",
		"ru": "Условия самодиагностики оператора — именованные функции-предикаты, которые смотрят только на граф; diagnose.AllFindings собирает их в одном постоянном порядке.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The substrate owns the diagnosis vocabulary and the tool only renders it, the same pattern as invariants; a fixed order keeps output stable. That no command inlines a predicate of its own is left to review.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-agent-never-lost"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestAllFindings_OrderFollowsRegistry"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/diagnose/finding.go", "internal/diagnose/signal.go", "internal/diagnose/finding_test.go"},
	DeclOrder:      201,
})

var _ = Requirements.MustRegister("R-tree-of-crystals-cognitive-trigger", ontology.Requirement{
	ID:             "R-tree-of-crystals-cognitive-trigger",
	Claim:          "Tree-of-crystals delegation shall fire when a sub-domain's detail granularity exceeds the director's altitude, independently of the φ-cap size trigger.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES R-claude-md-tree-of-crystals: the cognitive-trigger framing rested on the already-REJECTED φ-cap notion; the only real delegated trigger that survives is the CRYSTAL_CHARS warn threshold on the resident crystal (contextbudget), which is already first-class. No separate cognitive-trigger node is needed. — (was: Second trigger besides R-claude-md-budget-phi-cap: cognitive load, not token load. BUILD-TRIGGER: a heuristic detector exists (planned: count of distinct concerns per sub-domain crossing a threshold).)",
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
	DeclOrder:      96,
})
