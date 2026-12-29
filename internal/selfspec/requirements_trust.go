// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Trust Anchor and Signoff.
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-ai-presents-not-decides", ontology.Requirement{
	ID:    "R-ai-presents-not-decides",
	Topic: "decision",
	ClaimTexts: ontology.LocalizedText{
		"en": "The AI agent shall NEVER close a Conflict silently -- it presents with justification and defers every resolution to the human resolver.",
		"ru": "ИИ-агент НИКОГДА не закрывает конфликт молча: он представляет варианты с обоснованием и оставляет каждое решение человеку (resolver).",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "The hard boundary. If the AI resolves contradictions itself, invisibility returns — now AI-created. Made structural by check_resolver_not_a_member_owner.",
	Assumptions:    []string{"A-stakeholders-care"},
	Relations:      []ontology.Relation{},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      5,
})

var _ = Requirements.MustRegister("R-signoff-preserved-in-substrate", ontology.Requirement{
	ID:    "R-signoff-preserved-in-substrate",
	Topic: "decision",
	ClaimTexts: ontology.LocalizedText{
		"en": "A human-signed ConflictTransition or AssumptionTransition shall preserve in the graph node a Signoff that names the decider.",
		"ru": "Подписанный человеком ConflictTransition или AssumptionTransition сохраняет в узле графа подтверждение (Signoff) с именем решившего.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A signature that lives only in gitignored proposal files cannot be audited from the graph, and the variant chosen when a HELD conflict is decided, along with the rejected ones, must survive to prevent relitigation. Decisions made without a signoff stay valid (no forced migration). This does not bind the signature to git or cryptography (R-decided-by-verifiable-signature is open).",
	Assumptions:    []string{"A-stakeholders-care", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_signoff_chosen_variant_resolves", "check_decided_conflict_carries_signoff", "check_history_signoff_has_provenance", "check_history_signoff_decided_by_is_known_stakeholder", "TestApply_ConflictTransition_Decided", "TestApply_AssumptionTransition_Dead"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-06",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology/signoff.go", "internal/ontology/conflict.go", "internal/ontology/requirement.go", "internal/proposal/mutate.go", "internal/proposal/validate.go", "internal/invariants/typed_anchors.go", "internal/invariants/history_signoff_checks.go"},
	DeclOrder:      268,
})

var _ = Requirements.MustRegister("R-trust-anchor-delegation-explicit-only", ontology.Requirement{
	ID:    "R-trust-anchor-delegation-explicit-only",
	Topic: "decision",
	ClaimTexts: ontology.LocalizedText{
		"en": "Delegation of the resolver's personal-signature duty to an agent shall be valid ONLY when granted EXPLICITLY -- per-case or for a declared campaign in advance -- never implied or standing by default.",
		"ru": "Передать агенту обязанность личной подписи можно ТОЛЬКО ЯВНО — для отдельного случая или заранее для объявленной серии; она никогда не подразумевается и не действует постоянно по умолчанию.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The human signs personally unless he explicitly delegates, per case or for a campaign declared in advance (resolver verdict 2026-07-02); write access never implies delegation. No check can detect an implied delegation, and the delegate tool and delegation files do not exist yet.",
	Assumptions:    []string{"A-stakeholders-care", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-delegation-is-a-file"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      215,
})

var _ = Requirements.MustRegister("R-trust-anchor-mechanism", ontology.Requirement{
	ID:             "R-trust-anchor-mechanism",
	Topic:          "decision",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The resolver ruled that decided_by plus commit authorship, given per decision, is anchor enough and no cryptographic layer is required today (resolver verdict 2026-07-02). The checks prove only that the name is present and is a known Stakeholder, not that the person signed; commit authorship is read by people, not by the engine.",
	Assumptions:    []string{"A-stakeholders-care", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_decided_has_nonempty_decided_by", "check_decided_by_is_known_stakeholder"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology/conflict.go", "internal/invariants/conflict_decided_held.go", "internal/invariants/conflict_decided_held_test.go"},
	DeclOrder:      14,
	ImplementedBy:  []string{"internal/rules/conflict.go:Decider.IsKnown"},
})

var _ = Requirements.MustRegister("R-testimony-is-attributed", ontology.Requirement{
	ID:             "R-testimony-is-attributed",
	Topic:          "decision",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A signoff with no name is an unattributed silent pass.",
	Enforcement:    "ENFORCED",
	Enforceability: "ENFORCEABLE",
	EnforcedBy:     []string{"check_history_signoff_has_provenance"},
	CreatedAt:      "2026-12-28",
	SettledAt:      "2026-12-28",
	ImplementedBy:  []string{"internal/rules/signoff.go:Testimony.NamesDecider"},
})

var _ = Requirements.MustRegister("R-testimony-keeps-the-words", ontology.Requirement{
	ID:             "R-testimony-keeps-the-words",
	Topic:          "decision",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Without the words nobody can tell what was approved.",
	Enforcement:    "ENFORCED",
	Enforceability: "ENFORCEABLE",
	EnforcedBy:     []string{"check_history_signoff_has_provenance"},
	CreatedAt:      "2026-12-28",
	SettledAt:      "2026-12-28",
	ImplementedBy:  []string{"internal/rules/signoff.go:Testimony.KeepsWords"},
})
