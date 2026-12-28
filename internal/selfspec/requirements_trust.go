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
	ID:             "R-ai-presents-not-decides",
	Claim:          "The AI agent shall NEVER close a Conflict silently -- it presents with justification and defers every resolution to the human resolver.",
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
	ID:             "R-signoff-preserved-in-substrate",
	Claim:          "A resolver signoff on a DECIDED/HELD Conflict or a transitioned Assumption shall be preserved as a Signoff payload IN the graph node (not only in gitignored proposal JSON) -- decided_by, date, verbatim (optional), instrument and chosen_variant (for HELD->DECIDED) are auditable from the substrate.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "K2(a) from lens-1-ontology review: AssumptionTransition's decided_by was required at validation but the writer wrote only status+reason to the graph, so the signature evaporated into gitignored JSON -- R-trust-anchor-mechanism was not auditable from the substrate. K2(b): HELD->DECIDED erased Variants (the non-chosen implies/costs -- anti-relitigation cargo -- were overwritten); the chosen variant lived only as prose inside DECIDED(...). The Signoff payload is ontology.Signoff (internal/ontology/signoff.go): a struct (NOT a new node type, anti-RDF -- mirrors Variant's rationale) carrying DecidedBy + Date + Verbatim + Instrument + ChosenVariant, attached as *Signoff on Conflict.Signoff and Assumption.Signoff (internal/ontology/conflict.go, internal/ontology/assumption.go). The proposal writer builds it: ProposedConflictTransition.mutate (internal/proposal/mutate.go) sets c.Signoff = &ontology.Signoff{...} when the transition is a decision with a non-empty DecidedBy (Instrument defaults to SignoffInstrumentPersonal), and ProposedAssumptionTransition.mutate does the equivalent for assumptions; variants are preserved across HELD->DECIDED. Instrument (SignoffInstrumentPersonal / SignoffInstrumentDEL, internal/ontology/signoff.go) is an explicit seam for the future verifiable-signature wave (R-decided-by-verifiable-signature is OPEN -- this atom does NOT bind to git/crypto, only names the seam). check_signoff_chosen_variant_resolves (internal/invariants/typed_anchors.go) enforces a non-empty chosen_variant is the id of one of the conflict's variants; check_decided_conflict_carries_signoff enforces consistency (signoff.decided_by == conflict.decided_by) when a signoff is present, SOFT (pre-existing decisions without signoff are legitimate, no migration forcing). Task #335 (R4F-req-signoff, fourth external review) EXTENDED this requirement's enforced_by with two more checks -- check_history_signoff_has_provenance and check_history_signoff_decided_by_is_known_stakeholder (internal/invariants/history_signoff_checks.go) -- mirroring the EXACT precedent task #319 set on the sibling anchor R-gate-signoff-single-carrier (extend an existing Signoff-topic anchor's enforced_by rather than create a new standalone-claim requirement just to satisfy check_bijection_r_to_enforcer). These two checks generalize this requirement's own \"a signoff is auditable from the substrate\" claim to the shared ontology.HistoryEntry.Signoff field (Requirement/Assumption/Axis/EntityType/Process History) that ProposedRequirement/ProposedAssumptionRewrite can now optionally carry on an UPDATE (task #335): any HistoryEntry with a non-nil Signoff MUST carry non-empty decided_by/verbatim, and decided_by, when present, MUST resolve to a known Stakeholder -- the same auditability guarantee this requirement already makes for Conflict.Signoff/Assumption.Signoff, extended to the newer HistoryEntry.Signoff carrier. This domain (hotam-spec-self) currently has no landed HistoryEntry carrying a signoff (task #328's R-shared-projections-mode-independent/R-orientation-faq-answerable entries record real human decisions as free-text History.Summary with DecidedBy==\"\", the exact gap this task's new typed-signoff capability exists to close for FUTURE UPDATEs -- neither check retroactively flags those two entries, since Signoff is nil on both), so both new checks are honest zero-violation passes here today -- this UPDATE exists only to anchor them for the bijection discipline (R-bijection-r-to-enforcer), not to claim hotam-spec-self has adopted the new authoring obligation (that adoption decision is deliberately left DRAFT, unlanded, in proposals/task335-r4f-req-signoff/001-R-requirement-update-signoff-typed.json, pending resolver review).",
	Assumptions:    []string{"A-stakeholders-care", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_signoff_chosen_variant_resolves", "check_decided_conflict_carries_signoff", "check_history_signoff_has_provenance", "check_history_signoff_decided_by_is_known_stakeholder"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-06",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology/signoff.go", "internal/ontology/conflict.go", "internal/ontology/requirement.go", "internal/proposal/mutate.go", "internal/proposal/validate.go", "internal/invariants/typed_anchors.go", "internal/invariants/history_signoff_checks.go"},
	DeclOrder:      268,
})

var _ = Requirements.MustRegister("R-trust-anchor-delegation-explicit-only", ontology.Requirement{
	ID:             "R-trust-anchor-delegation-explicit-only",
	Claim:          "Delegation of the resolver's personal-signature duty to an agent shall be valid ONLY when granted EXPLICITLY -- per-case or for a declared campaign in advance -- never implied or standing by default.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "M5, REPLACES split into R-trust-anchor-mechanism + R-trust-anchor-delegation-explicit-only per atomicity discipline (R-requirement-claim-is-atomic). Resolver verdict 2026-07-02 (verbatim): «человек обязан сам подписать, если только явно не делегирует это в каждом случае или на кампанию вперед» (English: 'the human is obliged to sign personally, unless he explicitly delegates it, either per-case or for a campaign in advance'). This atom lands the EXCEPTION half: delegation is not the default and is not implicit from e.g. an agent being given repo write access -- it requires an explicit resolver grant, scoped either to one case or to a named campaign declared in advance. RETIRED MECHANISM (resolver triage decision B1, 2026-07-09, verbatim: «снести старую jsonl-систему делегаций полностью»): the original mechanism -- domains/hotam-spec-self/delegations.jsonl, a durable committed append-only JSONL ledger written by tools/record_delegation.py, cross-checked against Conflict.lifecycle markers by tests/test_delegation_marker_honesty.py -- has been torn down completely. The seed record DEL-1 is preserved verbatim as inert historical record in docs/development/DELEGATIONS-HISTORY.md and in the Conflict's own Signoff.instrument=\"DEL-1\" field (R-signoff-preserved-in-substrate), no longer mechanically cross-checked. NOT YET IMPLEMENTED: this claim is to be upheld by the file-based mechanism R-delegation-is-a-file established for task hand-offs -- a delegation is a versioned delegations/DG-<n>.md file, created and closed only via a delegate command, with git history as the audit trail. Neither the delegate tool nor the delegations/ file format exists: `delegate` is not registered in methodology.Tools at all (not even Planned), and no delegations/ directory exists. The resolver's decision principle still stands: delegation requires explicit, scoped, advance grant -- never implied from write access. When the delegate tool is implemented, the file-based mechanism (delegations/DG-<n>.md, created/closed via a hotam delegate command) should implement this. RECLASSIFIED 2026-07-13: enforceability ENFORCEABLE -> INHERENTLY_PROSE (agent consultation, fm) -- the normative condition (\"valid ONLY when granted EXPLICITLY, never implied\") governs a human act (the resolver's decision to delegate); a tool can record that a grant was made, but cannot structurally detect the ABSENCE of an implied delegation happening outside its own records. The mechanical remainder -- that a delegation grant, once made, is captured as a DG-file -- is the separate, genuinely enforceable concern of R-delegation-is-a-file (which stays ENFORCEABLE, pending the delegate tool).",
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
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "M5, REPLACES split into R-trust-anchor-mechanism + R-trust-anchor-delegation-explicit-only per atomicity discipline (R-requirement-claim-is-atomic). Resolver verdict 2026-07-02 (verbatim): «человек обязан сам подписать, если только явно не делегирует это в каждом случае или на кампанию вперед» (English: 'the human is obliged to sign personally, unless he explicitly delegates it, either per-case or for a campaign in advance'). This atom lands the DEFAULT (personal signature) half: the resolver's answer is that the existing decided_by + commit-author pairing IS the anchor; no additional cryptographic layer is required today. The mechanism is Conflict.DecidedBy (internal/ontology/conflict.go:48, a Stakeholder.id reference on every DECIDED Conflict) plus git commit authorship (the repo's own author trail). Cadence is 'per decision' (every DECIDED Conflict), not periodic -- the resolver signs each contradiction resolution as it happens, which is stronger than 'quarterly/per-PR' polling. ENFORCED by two atomic checks registered directly in the invariant registry (internal/invariants/conflict_decided_held.go): check_decided_has_nonempty_decided_by (asserts DecidedBy is non-empty on every DECIDED Conflict) and check_decided_by_is_known_stakeholder (asserts the DecidedBy value is a registered Stakeholder.id), both exercised by conflict_decided_held_test.go. (Historical note: enforced_by originally cited a thin non-registered delegator wrapping sub-checks in hotam_spec/invariants.py ~line 3415; the two current atomic checks ARE real ALL registry members, so the bijection holds without the delegator indirection.) Narrowed 2026-12-25 (docs/reviews/2026-12-25-framework-review.md, P1-1): the checks prove the name is present and known, not that the person signed: the signature is trusted via review (R-decided-by-verifiable-signature), and git commit authorship is read by people, not by the engine.",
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
