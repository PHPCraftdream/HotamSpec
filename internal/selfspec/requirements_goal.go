// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Goal (first-class target-state type).
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-goal-as-target-state", ontology.Requirement{
	ID:             "R-goal-as-target-state",
	Claim:          "A Goal shall be a desired target-state predicate; the Gap = (Goal - current state) is the work that drives a Process.",
	Owner:          "domain-user",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by R-goal-is-first-class-type + R-goal-target-kind-known + R-goal-owner-is-operator per atomicity discipline (R-requirement-claim-is-atomic). The original claim was mostly atomic but its enforced_by tuple covered three distinct rules.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      37,
})

var _ = Requirements.MustRegister("R-goal-is-first-class-type", ontology.Requirement{
	ID:    "R-goal-is-first-class-type",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Goal shall be its own first-class struct type (not a Requirement facet) with typed anchor 'GOAL-'.",
		"ru": "Goal — самостоятельная структура, а не сторона Requirement, с типизированным якорем 'GOAL-'.",
	},
	Owner:          "domain-user",
	Status:         "SETTLED",
	Why:            "A goal is a target state with its own lifecycle, not a property of a requirement, so it is a separate type with its own typed anchor.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-goal-as-target-state"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_typed_anchors_goal"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology/process.go", "internal/invariants/typed_anchors.go"},
	DeclOrder:      38,
})

var _ = Requirements.MustRegister("R-goal-owner-is-operator", ontology.Requirement{
	ID:    "R-goal-owner-is-operator",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Goal.owner shall reference an existing Operator.id.",
		"ru": "Goal.owner ссылается на существующий Operator.id.",
	},
	Owner:          "domain-user",
	Status:         "SETTLED",
	Why:            "A goal nobody is named to pursue is a wish: the gap between the target and today has no one to close it.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-goal-as-target-state"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_goal_owner_is_operator", "check_no_dangling_operator_refs"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      40,
})

var _ = Requirements.MustRegister("R-goal-target-kind-known", ontology.Requirement{
	ID:    "R-goal-target-kind-known",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Goal.target_state.kind shall be one of the declared TARGET_KINDS.",
		"ru": "Goal.target_state.kind — один из объявленных TARGET_KINDS.",
	},
	Owner:          "domain-user",
	Status:         "SETTLED",
	Why:            "How far a goal is from its target is measured differently for each kind of target, so an unknown kind gives no gap to work on.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-goal-as-target-state"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_goal_target_kind_known"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      39,
})

var _ = Requirements.MustRegister("R-goal-type-vs-facet", ontology.Requirement{
	ID:    "R-goal-type-vs-facet",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Goal shall be its own first-class struct type (not a Requirement facet), with typed anchor 'GOAL-' and its own GoalLifecycle.",
		"ru": "Goal — самостоятельная структура, а не сторона Requirement, с типизированным якорем 'GOAL-' и собственным GoalLifecycle.",
	},
	Owner:          "domain-user",
	Status:         "SETTLED",
	Why:            "The gap between a goal and the current state differs in meaning from a static requirement claim; as a Requirement facet it would lose the target-state meaning and the burn-down to zero. Decided 2026-06-30.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_typed_anchors_goal"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology/process.go", "internal/invariants/typed_anchors.go"},
	DeclOrder:      61,
})
