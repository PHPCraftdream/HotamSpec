// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Anchor and Assumption.
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-anchor-everything", ontology.Requirement{
	ID:             "R-anchor-everything",
	Topic:          "requirement",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "SETTLED: structurally enforced via independent checks in internal/invariants. check_typed_anchors_* (typed_anchors.go) fire when any R-/A-/C-/OP-/GOAL-/PR-/entity id lacks its typed prefix; check_section_anchors_known (self_reference.go) fires when any §-token in framework docstrings is absent from the glossary. An id stays short and stable for life: a rename keeps it through the registry. Together these make the anchor discipline machine-checkable at every invariant run.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_typed_anchors_requirement", "check_typed_anchors_assumption", "check_typed_anchors_conflict", "check_typed_anchors_operator", "check_typed_anchors_process", "check_typed_anchors_goal", "check_typed_anchors_entity", "check_section_anchors_known"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/invariants/typed_anchors.go", "internal/invariants/self_reference.go"},
	DeclOrder:      51,
	ImplementedBy:  []string{"internal/rules/node.go:Anchor.NamesItsKind"},
})

var _ = Requirements.MustRegister("R-anchor-taxonomy", ontology.Requirement{
	ID:    "R-anchor-taxonomy",
	Topic: "requirement",
	ClaimTexts: ontology.LocalizedText{
		"en": "The typed-anchor prefix set (R-/C-/A-/OP-/GOAL-/PR-/§) is frozen, with Axis.slug staying bare because axes are identified by slug within the graph's axes tuple rather than globally.",
		"ru": "Набор префиксов типизированных якорей (R-/C-/A-/OP-/GOAL-/PR-/§) заморожен; Axis.slug остаётся без префикса, потому что ось опознаётся по имени внутри набора осей графа, а не во всём проекте.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A frozen prefix set lets each node type be checked for its own anchor. Axis slugs stay bare because an axis is matched by exact slug inside its graph, so a prefix would be redundant.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_typed_anchors_requirement", "check_typed_anchors_assumption", "check_typed_anchors_conflict", "check_typed_anchors_operator", "check_typed_anchors_process", "check_typed_anchors_goal", "check_typed_anchors_entity", "check_section_anchors_known"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/invariants/typed_anchors.go", "internal/invariants/all_violations.go"},
	DeclOrder:      66,
})

var _ = Requirements.MustRegister("R-assumption-implements-state", ontology.Requirement{
	ID:             "R-assumption-implements-state",
	Topic:          "assumption",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Resolver verdict 2026-07-03: a status is needed for what we are trying and want to make true. HOLDS, UNCERTAIN and DEAD answer \"is this true?\"; IMPLEMENTS answers \"do we want it true and work toward it?\". So it is not unresolved doubt or a broken premise, and every change into or out of it needs a human signature, except a move to UNCERTAIN.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-conflict-is-connector-node"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_assumption_status_valid"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-03",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology/assumption.go", "internal/invariants/dangling.go", "internal/proposal/validate.go"},
	DeclOrder:      245,
	ImplementedBy:  []string{"internal/rules/node.go:Belief.IsKnown"},
})

var _ = Requirements.MustRegister("R-assumption-transition-kind-exists", ontology.Requirement{
	ID:    "R-assumption-transition-kind-exists",
	Topic: "assumption",
	ClaimTexts: ontology.LocalizedText{
		"en": "The proposal protocol shall include a ProposedAssumptionTransition kind (kind='AssumptionTransition') that changes an existing Assumption's status (HOLDS/UNCERTAIN/DEAD/IMPLEMENTS) in place via `hotam apply-proposal`, appending the reason to its statement and never deleting the node.",
		"ru": "В протоколе предложений есть вид ProposedAssumptionTransition (kind='AssumptionTransition'): через `hotam apply-proposal` он меняет статус существующего допущения (HOLDS/UNCERTAIN/DEAD/IMPLEMENTS) на месте, дописывает причину к его тексту и никогда не удаляет узел.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Without a way to change status, a dead assumption could never be marked and its fallout would never fire; the reason is appended so the falsification trail survives. DEAD and HOLDS need a human signature because they kill a premise or silence a review signal; UNCERTAIN only raises a question, so the agent may present it alone.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-conflict-is-connector-node"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestApply_AssumptionTransition_Dead"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-03",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/proposal/mutate.go", "internal/proposal/validate.go", "cmd/hotam/apply_proposal.go"},
	DeclOrder:      240,
})

var _ = Requirements.MustRegister("R-uncertain-assumptions-surface", ontology.Requirement{
	ID:             "R-uncertain-assumptions-surface",
	Topic:          "assumption",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A dead assumption raises drift fallout and a holding one is calm, but an uncertain one aged unnoticed even with dozens of requirements resting on it. The threshold of 5 dependents keeps low-impact doubt quiet and points the resolver to kill or re-affirm the assumption.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-agent-never-lost"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestDiagnoseSignals_P4UncertainAgingHighFanOut"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-03",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      242,
	ImplementedBy:  []string{"internal/rules/attention.go:Doubt.NeedsResolver"},
})
