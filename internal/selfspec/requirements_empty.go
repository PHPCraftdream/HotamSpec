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
	ID:             "R-empty-content-calm-banner",
	Claim:          "When the active domain has no content yet (empty graph), `hotam what-now` shall render a calm 'no content yet'-style signal, not an error.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "An error on missing content scares off new adopters who have not filled in their domain yet. This holds for an empty graph.json; a missing graph.json still makes what-now return a read error, which is a known gap.",
	Assumptions:    []string{"A-python-stack"},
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
	ID:             "R-empty-content-gen-notice",
	Claim:          "When the active domain has no content yet (missing or genuinely empty graph), `hotam gen-spec` shall NOT fail, and shall write ZERO files under docs/gen/ (full profile; the lightweight consumer profile additionally writes no project-shared framework/ files) — no 'no content yet' notice rendered into a placeholder-filled docs/gen/*.md set.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Failing on missing content would block regeneration for new adopters, while placeholder files for an unmodeled domain are output nobody asked for. A missing and an empty graph produce the same result; a malformed graph.json or a permission error still fails. The project-shared framework/ output of the full profile does not depend on domain content and is still written.",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-empty-content-is-legitimate"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestGenSpec_MissingGraphRendersCalmNotice"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"cmd/hotam/gen_spec.go", "internal/loader/loader.go", "internal/generator/common.go", "cmd/hotam/init_cmd.go"},
	DeclOrder:      109,
	ImplementedBy:  []string{"cmd/hotam/gen_spec.go:genSpecStaged"},
	VerifiedBy:     []string{"cmd/hotam/gen_spec_test.go:TestGenSpec_MissingGraphRendersCalmNotice"},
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
	ID:             "R-empty-content-wellformed",
	Claim:          "A freshly-cloned framework with an empty graph shall pass all structural invariants: an empty graph is well-formed.",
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
	ID:             "R-uncrystallizable-automated",
	Claim:          "Detection of 'uncrystallizable knowledge = missing type' is human judgment: the operator records the candidate in the graph as an OPEN requirement (or a DRAFT), and the resolver decides whether to add the ontology type.",
	Owner:          "framework-reviewer",
	Status:         "SETTLED",
	Why:            "Deciding to add an ontology type is the resolver's judgment; automating it would violate R-ai-presents-not-decides. The operator records the signal as a graph node (R-uncrystallizable-is-missing-type), and no check can enforce that judgment. Decided 2026-06-30.",
	Assumptions:    []string{"A-most-knowledge-crystallizable"},
	Relations:      []ontology.Relation{},
	Enforcement:    "STRUCTURAL",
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
	ID:             "R-uncrystallizable-is-missing-type",
	Claim:          "Knowledge an operator cannot crystallize as any existing node shall be RECORDED as a candidate missing ontology type for resolver review (not auto-acted).",
	Owner:          "framework-reviewer",
	Status:         "SETTLED",
	Why:            "SETTLED (P6): the meta-signal surface exists — when the §Conscience Hypothesis property-sweep finds a class of contradictions that no existing critical-core invariant can express, the property-test failure IS the recording mechanism (a clear, machine-visible meta-signal that a new type is needed). The resolver still decides whether to add the type; the recording itself is now structural, not manual.",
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
	DeclOrder:      57,
})
