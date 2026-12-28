// Reasons for atoms that discovery derives; the claim and the links come from
// the recordings.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-acceptance-standing", ontology.Requirement{
	ID:             "R-acceptance-standing",
	Topic:          "reading",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "An acceptance covers only the pair the person saw. Without this an old signature would keep approving a rule whose text, code or test has since changed.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestTakeShowsAcceptance"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/rules/record.go:Acceptance.Standing"},
})

var _ = Requirements.MustRegister("R-aspiration-decay-days", ontology.Requirement{
	ID:             "R-aspiration-decay-days",
	Topic:          "assumption",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "An aspiration is never counted as doubt or as a dead premise, so only age brings it back. The limit sets how long it may go unaffirmed.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestReflectImplementsDecay_Fires", "TestReflectImplementsDecay_DoesNotFireRecent"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/rules/signal.go:Aspiration.DecayDays"},
})

var _ = Requirements.MustRegister("R-aspiration-is-decayed", ontology.Requirement{
	ID:             "R-aspiration-is-decayed",
	Topic:          "assumption",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "An aspiration nobody affirms ages silently. Without this rule an abandoned aim would stay on the books as work in progress.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestReflectImplementsDecay_Fires", "TestReflectImplementsDecay_NonImplementsSkipped"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/rules/signal.go:Aspiration.IsDecayed"},
})

var _ = Requirements.MustRegister("R-catalog-supported", ontology.Requirement{
	ID:             "R-catalog-supported",
	Topic:          "language",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Generated service text exists only for languages with a catalog. Without this check a domain could ask for a language the engine cannot write.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestSupportedCatalogLocales"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/localization/atoms.go:Catalog.Supported"},
})

var _ = Requirements.MustRegister("R-catalog-translated", ontology.Requirement{
	ID:             "R-catalog-translated",
	Topic:          "language",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Every service phrase needs its own authored translation. Without this a document in one language would silently lose or mix in text of another.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestLookupAndTextRefuseMissingTranslationsWithoutFallback"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/localization/atoms.go:Catalog.Translated"},
})

var _ = Requirements.MustRegister("R-chosen-way-is-on-record", ontology.Requirement{
	ID:             "R-chosen-way-is-on-record",
	Topic:          "decision",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A signed choice means something only among the variants that were offered. Without this a signoff could record a way out that the conflict never had.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_signoff_chosen_variant_resolves"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/rules/signoff.go:ChosenWay.IsOnRecord"},
})

var _ = Requirements.MustRegister("R-citation-has-runnable-code", ontology.Requirement{
	ID:             "R-citation-has-runnable-code",
	Topic:          "proof",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A type has no executable lines, so no test run can show it was executed. Without this a settled requirement could claim an implementation that the coverage proof never checks.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_scenario_executes_impl"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/rules/domain.go:Citation.HasRunnableCode"},
})

var _ = Requirements.MustRegister("R-claim-authority-is-binding", ontology.Requirement{
	ID:             "R-claim-authority-is-binding",
	Topic:          "atom",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Where claims come from proofs, a hand-written text must not differ from what the proof records. Full discipline alone is not consent to this, so domains that never asked keep their own wording.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_claim_matches_scenario"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/rules/domain.go:ClaimAuthority.IsBinding"},
})

var _ = Requirements.MustRegister("R-closeable-debt-is-piled-up", ontology.Requirement{
	ID:             "R-closeable-debt-is-piled-up",
	Topic:          "attention",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Settled requirements that a test could prove today and none does should not grow unnoticed. A small number is tolerated so the reader is not interrupted for every one.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestReflectUnenforcedSettled_CloseableNowCounts"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/rules/signal.go:CloseableDebt.IsPiledUp"},
})

var _ = Requirements.MustRegister("R-closeable-debt-tolerated", ontology.Requirement{
	ID:             "R-closeable-debt-tolerated",
	Topic:          "attention",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The limit separates a few unproven requirements from a pile. Without it the debt would either always be raised or never.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestReflectUnenforcedSettled_CloseableNowCounts"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/rules/signal.go:CloseableDebt.Tolerated"},
})

var _ = Requirements.MustRegister("R-door-stays-open", ontology.Requirement{
	ID:             "R-door-stays-open",
	Topic:          "opt-in",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "An opt-in adds obligations. Without this a domain could escape a failing check by deleting the flag from its manifest.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_discipline_ratchet", "check_claim_authority_ratchet", "check_public_surface_authority_ratchet", "check_scenario_authority_ratchet", "check_atom_shape_ratchet"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/rules/door.go:Door.StaysOpen"},
})

var _ = Requirements.MustRegister("R-doubt-threshold", ontology.Requirement{
	ID:             "R-doubt-threshold",
	Topic:          "assumption",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The number keeps small doubts out of the list of next actions, so that doubt which many requirements rest on stands out.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestDiagnoseSignals_P4UncertainAgingHighFanOut", "TestDiagnoseSignals_P4UncertainAgingLowFanOut"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/rules/attention.go:Doubt.Threshold"},
})

var _ = Requirements.MustRegister("R-draft-backlog-is-overhung", ontology.Requirement{
	ID:             "R-draft-backlog-is-overhung",
	Topic:          "attention",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Drafts piling up mean decisions are not being taken. Without the signal they would accumulate unnoticed beside the settled requirements.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestReflectDraftOverhang_Fires", "TestReflectDraftOverhang_HalfBoundary"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/rules/signal.go:DraftBacklog.IsOverhung"},
})

var _ = Requirements.MustRegister("R-marked-pair-state", ontology.Requirement{
	ID:             "R-marked-pair-state",
	Topic:          "reading",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A reading is true only of the text and code it read. Without this a verdict of matches would keep standing after either side changed.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestMarkGoesStaleWhenCodeChanges"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/rules/record.go:MarkedPair.State"},
})

var _ = Requirements.MustRegister("R-missing-translation-message", ontology.Requirement{
	ID:             "R-missing-translation-message",
	Topic:          "language",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The author has to know which locale and which template to translate. A general failure would leave them searching the catalogs.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestLookupAndTextRefuseMissingTranslationsWithoutFallback"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/localization/atoms.go:MissingTranslation.Message"},
})

var _ = Requirements.MustRegister("R-placement-is-framework-invariant", ontology.Requirement{
	ID:             "R-placement-is-framework-invariant",
	Topic:          "crystal",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Guarantees of the framework's own machinery are kept out of the constitution index, so they need their own page. Without it they would drop out of the reader's view.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestFrameworkPartitionPreservesSettledObligationsAndExcludesDrafts"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/rules/crystal.go:Placement.IsFrameworkInvariant"},
})

var _ = Requirements.MustRegister("R-review-due-soon-window", ontology.Requirement{
	ID:             "R-review-due-soon-window",
	Topic:          "attention",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A review needs notice before its date. The window sets how early the reader is warned.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestClassify_TableDriven"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/freshness/review.go:Review.DueSoonWindow"},
})

var _ = Requirements.MustRegister("R-review-is-due-soon", ontology.Requirement{
	ID:             "R-review-is-due-soon",
	Topic:          "attention",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Warning ahead lets a review happen before it is late. Without it a date would show up only after it was missed.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestClassify_TableDriven"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/freshness/review.go:Review.IsDueSoon"},
})

var _ = Requirements.MustRegister("R-review-is-never-reviewed", ontology.Requirement{
	ID:             "R-review-is-never-reviewed",
	Topic:          "attention",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A requirement with no dates can never become overdue. Without its own state it would look fresh forever.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestClassify_TableDriven"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/freshness/review.go:Review.IsNeverReviewed"},
})

var _ = Requirements.MustRegister("R-review-is-overdue", ontology.Requirement{
	ID:             "R-review-is-overdue",
	Topic:          "attention",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A review date is a promise to look again. Without this a missed date would pass unnoticed; the date itself still counts as on time.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestClassify_TableDriven", "TestOverdueDays"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/freshness/review.go:Review.IsOverdue"},
})

var _ = Requirements.MustRegister("R-signed-decision-is-consistent", ontology.Requirement{
	ID:             "R-signed-decision-is-consistent",
	Topic:          "decision",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The conflict and its signoff both say who decided. If they could differ, the record would not show who is accountable. A missing signoff is allowed.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_decided_conflict_carries_signoff"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/rules/signoff.go:SignedDecision.IsConsistent"},
})

var _ = Requirements.MustRegister("R-testimony-is-by-stakeholder", ontology.Requirement{
	ID:             "R-testimony-is-by-stakeholder",
	Topic:          "decision",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A free-text name (a typo, a role label) cannot be traced to an accountable person. A signoff with no name is left to the attribution rule.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_history_signoff_decided_by_is_known_stakeholder"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/rules/signoff.go:Testimony.IsByStakeholder"},
})

var _ = Requirements.MustRegister("R-shelf-is-in-contents", ontology.Requirement{
	ID:             "R-shelf-is-in-contents",
	Topic:          "requirement",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A requirement outside the table of contents is on no topic page, so a reader who follows the contents never meets it. A domain that lists no topics promises nothing.",
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_requirement_topic_listed"},
	Enforceability: "ENFORCEABLE",
	ImplementedBy:  []string{"internal/rules/topic.go:Shelf.IsInContents"},
})
