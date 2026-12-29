// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Lifecycle and State Machine.
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-lifecycle-abstraction", ontology.Requirement{
	ID:             "R-lifecycle-abstraction",
	Claim:          "A generic hotam_spec.lifecycle (State / Transition / Lifecycle) shall be introduced; Requirement.status and Conflict.lifecycle shall validate against framework-supplied Lifecycle constants.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES split into R-lifecycle-type-exists + R-lifecycle-validates-requirement + R-lifecycle-validates-conflict (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-lifecycle-type-exists + R-lifecycle-validates-requirement + R-lifecycle-validates-conflict (wave 2, decided by framework-author 2026-06-30) — (was: Built: hotam_spec/lifecycle.py ships REQUIREMENT_STATUS_LIFECYCLE and CONFLICT_LIFECYCLE; check_status_in_lifecycle validates stored values against them on every invariant run (P1).))",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_status_in_lifecycle", "test_lifecycle.py"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      26,
})

var _ = Requirements.MustRegister("R-lifecycle-type-exists", ontology.Requirement{
	ID:    "R-lifecycle-type-exists",
	Topic: "lifecycle",
	ClaimTexts: ontology.LocalizedText{
		"en": "A generic lifecycle module shall define State, Transition, and Lifecycle types.",
		"ru": "Общий модуль жизненных циклов определяет типы State, Transition и Lifecycle.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Lifecycle is the single shared mechanism that requirement, conflict and other statuses are validated against.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-lifecycle-abstraction"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestCanonicalLifecyclesSanity"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology/lifecycle.go", "internal/ontology/graph_smoke_test.go"},
	DeclOrder:      118,
	ImplementedBy:  []string{"internal/ontology/lifecycle.go:Lifecycle"},
	VerifiedBy:     []string{"internal/ontology/graph_smoke_test.go:TestCanonicalLifecyclesSanity"},
})

var _ = Requirements.MustRegister("R-lifecycle-validates-conflict", ontology.Requirement{
	ID:             "R-lifecycle-validates-conflict",
	Topic:          "conflict",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The next step and every list of conflicts depend on the state. A conflict in an unknown state would fall out of all of them unnoticed.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-lifecycle-abstraction"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_conflict_lifecycle_in_lifecycle"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      120,
	ImplementedBy:  []string{"internal/rules/conflict.go:Stage.IsConflictStage"},
})

var _ = Requirements.MustRegister("R-lifecycle-validates-goal", ontology.Requirement{
	ID:             "R-lifecycle-validates-goal",
	Topic:          "lifecycle",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A goal in an unknown state is neither pursued nor finished, so nobody would be told to work on it.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_goal_lifecycle_in_lifecycle"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      122,
	ImplementedBy:  []string{"internal/rules/operator.go:GoalStage.IsKnown"},
})

var _ = Requirements.MustRegister("R-lifecycle-validates-operator", ontology.Requirement{
	ID:             "R-lifecycle-validates-operator",
	Topic:          "operator",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The state says whether an operator can take work. An unknown one leaves that undecided.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_operator_lifecycle_in_lifecycle"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      121,
	ImplementedBy:  []string{"internal/rules/operator.go:OperatorStage.IsKnown"},
})

var _ = Requirements.MustRegister("R-lifecycle-validates-requirement", ontology.Requirement{
	ID:             "R-lifecycle-validates-requirement",
	Topic:          "requirement",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The status decides whether a requirement binds anyone. A mistyped one would drop it from the documents and the checks unnoticed.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-lifecycle-abstraction"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_requirement_status_in_lifecycle"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      119,
	ImplementedBy:  []string{"internal/rules/requirement.go:RequirementStage.IsKnown"},
})

var _ = Requirements.MustRegister("R-statemachine-deterministic", ontology.Requirement{
	ID:             "R-statemachine-deterministic",
	Topic:          "lifecycle",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A lifecycle with two transitions for the same state and event has no defined next state. The check covers every lifecycle the framework ships; a lifecycle a domain declares for its own entity type is not checked.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-statemachine-wellformedness"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_canonical_lifecycles_wellformed"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      46,
	ImplementedBy:  []string{"internal/rules/machine.go:Machine.IsDeterministic"},
})

var _ = Requirements.MustRegister("R-statemachine-guard-on-assumption", ontology.Requirement{
	ID:             "R-statemachine-guard-on-assumption",
	Topic:          "lifecycle",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A guard may name the assumption it rests on (Transition.guard_assumption, optional), and a name that does not resolve is a dangling reference. The check proves only that it resolves: nothing reports a guard whose assumption has died. It covers the lifecycles of entity types, not those of processes.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-statemachine-wellformedness"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_transition_guard_assumption_resolves"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      48,
	ImplementedBy:  []string{"internal/rules/machine.go:GuardPremise.IsOnRecord"},
})

var _ = Requirements.MustRegister("R-statemachine-reachable", ontology.Requirement{
	ID:             "R-statemachine-reachable",
	Topic:          "lifecycle",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "An unreachable state is a dead part of the machine. The check covers every lifecycle the framework ships; a lifecycle a domain declares for its own entity type is not checked.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-statemachine-wellformedness"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_canonical_lifecycles_wellformed"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      45,
	ImplementedBy:  []string{"internal/rules/machine.go:Machine.IsReachable"},
})

var _ = Requirements.MustRegister("R-statemachine-terminal-or-cyclic", ontology.Requirement{
	ID:             "R-statemachine-terminal-or-cyclic",
	Topic:          "lifecycle",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A machine that can neither end nor go round leaves its object stuck halfway. The author declares a machine cyclic; the check takes that word and does not look for the cycle.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-statemachine-wellformedness"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_canonical_lifecycles_wellformed"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      47,
	ImplementedBy:  []string{"internal/rules/machine.go:Machine.CanRest"},
})

var _ = Requirements.MustRegister("R-statemachine-wellformedness", ontology.Requirement{
	ID:             "R-statemachine-wellformedness",
	Claim:          "Every modeled state machine shall be reachable, deterministic, and terminal (or explicitly cyclic); a transition guard may rest on an Assumption (the behavioral drift seam).",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by R-statemachine-reachable + R-statemachine-deterministic + R-statemachine-terminal-or-cyclic + R-statemachine-guard-on-assumption per atomicity discipline (R-requirement-claim-is-atomic). The original claim mixed four concerns: reachability, determinism, termination, guard-on-assumption.",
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
	DeclOrder:      44,
})
