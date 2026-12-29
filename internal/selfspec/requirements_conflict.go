// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Conflict (tension graph connector node, resolution).
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-axes-as-module-constant", ontology.Requirement{
	ID:             "R-axes-as-module-constant",
	Claim:          "The controlled vocabulary of axes shall live as a module-level REGISTRY in hotam_spec.axis.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by per-graph TensionGraph.axes. A module-level registry bakes a specific business vocabulary (latency-vs-completeness, privacy-vs-analytics, ...) into the content-free framework. Each domain owns its own vocabulary.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      103,
})

var _ = Requirements.MustRegister("R-axis-controlled-vocab", ontology.Requirement{
	ID:            "R-axis-controlled-vocab",
	Topic:         "conflict",
	Why:           "Conflicts CLUSTER by axis — many C-nodes on one axis = one architectural choice. Free-text axes would fragment the cluster and hide the clustering signal.",
	Assumptions:   []string{"A-text-grounded-in-models"},
	Relations:     []ontology.Relation{{Kind: "replaces", Target: "R-axes-as-module-constant"}},
	EnforcedBy:    []string{"check_axis_in_registry"},
	CreatedAt:     "2026-06-30",
	SettledAt:     "2026-06-30",
	ImplementedBy: []string{"internal/rules/conflict.go:AxisChoice.IsDeclared"},
})

var _ = Requirements.MustRegister("R-axis-gatekeeper-policy", ontology.Requirement{
	ID:    "R-axis-gatekeeper-policy",
	Topic: "conflict",
	ClaimTexts: ontology.LocalizedText{
		"en": "Axis-duplicate gatekeeping shall be a mandatory part of the axis-creation path (confront-style similarity check at creation time), refusing near-duplicate axes unless overridden by an explicit --force-new justification.",
		"ru": "Проверка на повтор — обязательная часть создания оси: при создании ось сравнивается с имеющимися по сходству, как в confront, и почти совпадающая ось отвергается, если только её не проводят явным обоснованием --force-new.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "Resolver accepted 2026-07-02: the duplicate gatekeeper is born with the axis-creation door, not switched on later, because near-duplicate axes split conflict clusters. The create-axis command is not built yet.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/diagnose/confront.go", "internal/methodology/tools_data.go"},
	DeclOrder:      16,
	BlockedOn:      "blocked on the create_axis tool (Planned) — the gatekeeper check is part of the creation path",
})

var _ = Requirements.MustRegister("R-conflict-addressing-resolves-variables", ontology.Requirement{
	ID:    "R-conflict-addressing-resolves-variables",
	Topic: "conflict",
	ClaimTexts: ontology.LocalizedText{
		"en": "`hotam apply-proposal` shall locate the Conflict a proposal addresses by its exact string ID and shall refuse an unknown ID, leaving the graph unchanged.",
		"ru": "`hotam apply-proposal` находит конфликт, к которому относится предложение, по точной строке id и отвергает неизвестный id, не меняя граф.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A conflict that cannot be addressed cannot be transitioned, and the standing stalled-conflict action could never be landed; an unknown id must change nothing.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestApply_ConflictTransition_DirectIDResolves_UnknownIDErrors"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/proposal/mutate.go", "internal/proposal/apply.go"},
	DeclOrder:      202,
})

var _ = Requirements.MustRegister("R-conflict-held-state", ontology.Requirement{
	ID:    "R-conflict-held-state",
	Topic: "conflict",
	ClaimTexts: ontology.LocalizedText{
		"en": "Conflict.lifecycle shall admit a HELD(reason) state, and a ConflictTransition into it without decided_by shall be refused.",
		"ru": "Conflict.lifecycle допускает состояние HELD(причина), а ConflictTransition в него без decided_by отвергается.",
	},
	Owner:          "framework-reviewer",
	Status:         "SETTLED",
	Why:            "Resolver verdict 2026-07-02: a contradiction that cannot be resolved by changing its parties becomes a lasting entity. HELD is that quiescent resting point, the same node with a new lifecycle value, and it needs the same human signature as DECIDED so the AI cannot silently call a tension unresolvable.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-unresolvable-conflict-carries-variants"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_conflict_lifecycle_in_lifecycle", "check_canonical_lifecycles_wellformed", "TestApply_RefusesWhatTheRulesRefuse"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-02",
	SourceRefs:     []string{},
	DeclOrder:      223,
})

var _ = Requirements.MustRegister("R-conflict-is-connector-node", ontology.Requirement{
	ID:    "R-conflict-is-connector-node",
	Topic: "conflict",
	ClaimTexts: ontology.LocalizedText{
		"en": "A contradiction shall be modeled as a first-class Conflict node with an axis, a context and a resolver, never as a conflict relation between requirements.",
		"ru": "Противоречие моделируется отдельным узлом Conflict с осью, контекстом и тем, кто его решает (resolver), и никогда — связью «конфликт» между требованиями.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "An edge holds nothing; a node holds knowledge belonging to neither party (the axis, the context, the shared root) -- that is what makes contradictions first-class and clusterable.",
	Assumptions:    []string{"A-conflict-is-a-node-not-an-edge"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_conflict_has_axis", "check_conflict_has_context", "check_conflict_has_resolver", "check_no_dangling_requirement_relations"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology/conflict.go", "internal/ontology/graph_smoke_test.go"},
	DeclOrder:      2,
	ImplementedBy:  []string{"internal/ontology/conflict.go:Conflict"},
	VerifiedBy:     []string{"internal/ontology/graph_smoke_test.go:TestConflictPredicates"},
})

var _ = Requirements.MustRegister("R-conflict-min-two-members", ontology.Requirement{
	ID:            "R-conflict-min-two-members",
	Topic:         "conflict",
	Why:           "A connector node connects at least two parties. Single-member 'conflicts' are degenerate.",
	Assumptions:   []string{"A-stakeholders-care"},
	EnforcedBy:    []string{"check_conflict_min_two_members"},
	CreatedAt:     "2026-06-30",
	SettledAt:     "2026-06-30",
	ImplementedBy: []string{"internal/rules/conflict.go:Sides.AreAtLeastTwo"},
})

var _ = Requirements.MustRegister("R-conflict-resolved-in-members-or-mediator", ontology.Requirement{
	ID:    "R-conflict-resolved-in-members-or-mediator",
	Topic: "conflict",
	ClaimTexts: ontology.LocalizedText{
		"en": "A Conflict shall be resolved only through in-graph changes -- amending its conflicting member objects and/or introducing an additional mediating entity that dissolves the tension -- never by a decision taken outside the graph.",
		"ru": "Конфликт разрешается только изменениями внутри графа: правкой его противоречащих сторон и/или введением посредника, который снимает напряжение, — и никогда решением, принятым вне графа.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Otherwise a conflict is \"solved in the chat\" and left dangling. Resolver verdict 2026-07-05: contradictions are resolved inside the conflicting objects or by creating an additional entity, or both. No check can compare the graph with the world, so this stays discipline; rationale and human signature are checked elsewhere.",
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
	DeclOrder:      259,
})

var _ = Requirements.MustRegister("R-conflict-structurally-visible", ontology.Requirement{
	ID:             "R-conflict-structurally-visible",
	Owner:          "framework-author",
	Claim:          "A conflict names its axis, the context where its sides collide and its resolver.",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by R-conflict-names-its-axis + R-conflict-names-its-context + R-conflict-names-its-resolver: three rules that the checks report one by one.",
	Assumptions:    []string{"A-stakeholders-care"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      78,
})

var _ = Requirements.MustRegister("R-decided-by-verifiable-signature", ontology.Requirement{
	ID:    "R-decided-by-verifiable-signature",
	Topic: "decision",
	ClaimTexts: ontology.LocalizedText{
		"en": "The decided_by resolver signature shall stay a free string trusted via review; binding it to a verifiable signal (git commit authorship, a cryptographic signature) is the job of an external identity system, which the Signoff instrument field leaves room for.",
		"ru": "Подпись decided_by остаётся свободной строкой, которой доверяют через просмотр; привязать её к проверяемому признаку (автору коммита, криптографической подписи) — дело внешней системы удостоверения, для которой в Signoff оставлено поле instrument.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Resolver verdict 2026-07-10: the framework builds no signature verification; that is the job of an external identity system, and Signoff.Instrument is its seam, so a new system changes the value, not the record shape. Revisit when a second human resolver appears, as trust in a free string then matters more.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-07-05",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology/signoff.go"},
	DeclOrder:      263,
})

var _ = Requirements.MustRegister("R-decided-conflict-justifies-itself", ontology.Requirement{
	ID:            "R-decided-conflict-justifies-itself",
	Topic:         "decision",
	Why:           "Anti-relitigation — a DECIDED conflict without recorded reasoning gets re-litigated. Distinct from R-decided-needs-human-signoff (about decided_by attribution) — this is about the resolution's justification.",
	Assumptions:   []string{"A-stakeholders-care"},
	EnforcedBy:    []string{"check_decided_has_rationale_or_derived"},
	CreatedAt:     "2026-06-30",
	SettledAt:     "2026-06-30",
	ImplementedBy: []string{"internal/rules/conflict.go:Outcome.IsJustified"},
})

var _ = Requirements.MustRegister("R-decided-needs-human-signoff", ontology.Requirement{
	ID:            "R-decided-needs-human-signoff",
	Topic:         "decision",
	Owner:         "framework-reviewer",
	Why:           "This makes the hard boundary structural at the decision moment: the AI cannot silently write DECIDED without naming a human who is outside the conflict's members. REVISIT_WHEN also stops a conflict from blocking, so it carries the same lock.",
	Assumptions:   []string{"A-stakeholders-care"},
	EnforcedBy:    []string{"check_decided_has_nonempty_decided_by", "check_decided_by_is_known_stakeholder", "check_decided_by_not_member_owner"},
	CreatedAt:     "2026-06-30",
	SettledAt:     "2026-06-30",
	ImplementedBy: []string{"internal/rules/conflict.go:Decider.IsNamed"},
})

var _ = Requirements.MustRegister("R-held-carries-variants", ontology.Requirement{
	ID:            "R-held-carries-variants",
	Topic:         "decision",
	Owner:         "framework-reviewer",
	Why:           "A variant is payload on the Conflict, not a graph node, for the same reason axis and context are fields. At least two distinct variants are needed for a real choice, and each has a typed V- id so it can be cited.",
	Assumptions:   []string{"A-bootstrap-self-applies"},
	Relations:     []ontology.Relation{{Kind: "replaces", Target: "R-unresolvable-conflict-carries-variants"}},
	EnforcedBy:    []string{"check_held_has_min_two_variants", "check_typed_anchors_variant", "check_held_has_nonempty_decided_by", "check_held_by_is_known_stakeholder", "check_held_by_not_member_owner"},
	CreatedAt:     "2026-07-02",
	SettledAt:     "2026-07-12",
	SourceRefs:    []string{"internal/ontology/conflict.go", "internal/invariants/conflict_decided_held.go", "internal/invariants/typed_anchors.go"},
	ImplementedBy: []string{"internal/rules/conflict.go:Choice.IsOpen"},
})

var _ = Requirements.MustRegister("R-latent-connectors-cluster-by-assumption", ontology.Requirement{
	ID:    "R-latent-connectors-cluster-by-assumption",
	Topic: "conflict",
	ClaimTexts: ontology.LocalizedText{
		"en": "Latent-connector suspects shall be grouped into one cluster per shared-assumption signature, not listed only as separate requirement pairs.",
		"ru": "Подозрения на скрытую связь собираются в одну группу на каждый набор общих допущений, а не только перечисляются отдельными парами требований.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Many pairs sharing one assumption drown a genuinely distinct candidate; one action per shared-assumption cluster makes the review the size of the decision space while every pair stays visible. Raising a threshold would only move the noise.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestLatentConnectorSuspectsAndClusters"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology/graph_traversal.go", "internal/diagnose/signal.go"},
	DeclOrder:      204,
})

var _ = Requirements.MustRegister("R-presented-pending-decision-type", ontology.Requirement{
	ID:    "R-presented-pending-decision-type",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every proposal file in the repository shall live under proposals/ or domains/<name>/proposals/.",
		"ru": "Каждый файл предложения в репозитории лежит в proposals/ или в domains/<name>/proposals/.",
	},
	Owner:          "framework-reviewer",
	Status:         "SETTLED",
	Why:            "Resolver verdict 2026-07-02: proposals are tracked in a separate folder. A folder per wave or task, the absence of a pending/applied split and of a graph node for a pending proposal are design choices that the location check does not prove.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestProposalFilesLiveUnderProposals"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"cmd/hotam/what_now.go", "internal/diagnose/signal.go"},
	DeclOrder:      205,
})

var _ = Requirements.MustRegister("R-proposed-conflict-kind-exists", ontology.Requirement{
	ID:    "R-proposed-conflict-kind-exists",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "The proposal protocol shall include a ProposedConflict kind (kind='Conflict') that materializes a new Conflict node in the active domain's graph via `hotam apply-proposal`.",
		"ru": "В протоколе предложений есть вид ProposedConflict (kind='Conflict'): через `hotam apply-proposal` он создаёт в графе активного домена новый узел Conflict.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Without a creation proposal the loop could move conflicts but never materialize one. The id is computed from axis and context, the axis must already exist, at least two members are needed, and the resolver must own none of them.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestApply_Conflict_Create"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/proposal/types.go", "internal/proposal/mutate.go", "internal/proposal/validate.go", "cmd/hotam/apply_proposal.go"},
	DeclOrder:      203,
})

var _ = Requirements.MustRegister("R-proposed-stakeholder-kind-exists", ontology.Requirement{
	ID:    "R-proposed-stakeholder-kind-exists",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "The proposal protocol shall include a ProposedStakeholder kind (Kind=\"Stakeholder\") that materializes a new Stakeholder node in the active domain's graph by appending to g.Stakeholders, refusing a duplicate id.",
		"ru": "В протоколе предложений есть вид ProposedStakeholder (Kind=\"Stakeholder\"): он создаёт в графе активного домена новую заинтересованную сторону, добавляя её в g.Stakeholders, и отвергает повторный id.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A resolver must own no member of a conflict, so a new domain needs at least two stakeholders before any tension can be held; without this proposal a newcomer is stuck, since the graph is writable only through proposals.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestApply_Stakeholder"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-03",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/proposal/types.go", "internal/proposal/mutate.go", "internal/ontology/stakeholder.go"},
	DeclOrder:      243,
})

var _ = Requirements.MustRegister("R-resolver-distinct-from-owners", ontology.Requirement{
	ID:            "R-resolver-distinct-from-owners",
	Topic:         "decision",
	Why:           "A tension lives BETWEEN stakeholders; if the resolver owned a side, the tension would be judged by an interested party and quietly resolved in their favor. The structural twin of R-ai-presents-not-decides. That the resolver is a stakeholder of the graph at all is checked apart, by check_no_dangling_conflict_refs.",
	Assumptions:   []string{"A-stakeholders-care"},
	EnforcedBy:    []string{"check_resolver_not_a_member_owner"},
	CreatedAt:     "2026-06-30",
	SettledAt:     "2026-06-30",
	ImplementedBy: []string{"internal/rules/conflict.go:Judge.IsOutside"},
})

var _ = Requirements.MustRegister("R-stable-conflict-identity", ontology.Requirement{
	ID:            "R-stable-conflict-identity",
	Topic:         "conflict",
	Why:           "Identity from the tension itself lets the node survive renaming or splitting of its member requirements — only its edges update.",
	EnforcedBy:    []string{"check_conflict_id_matches_identity"},
	CreatedAt:     "2026-06-30",
	SettledAt:     "2026-06-30",
	ImplementedBy: []string{"internal/rules/conflict.go:Identity.IsDerived"},
})

var _ = Requirements.MustRegister("R-unresolvable-classified-by-human", ontology.Requirement{
	ID:    "R-unresolvable-classified-by-human",
	Topic: "conflict",
	ClaimTexts: ontology.LocalizedText{
		"en": "Classifying a Conflict as unresolvable-by-amending-its-members shall be a human judgment, never an automated AI inference.",
		"ru": "Признать, что конфликт нельзя разрешить правкой его сторон, может только человек; ИИ никогда не выводит этого автоматически.",
	},
	Owner:          "framework-reviewer",
	Status:         "SETTLED",
	Why:            "No heuristic or detector is proposed: deciding that a tension will not yield to amending its members is the resolver's call. The AI only presents variants afterwards, and the move to HELD needs decided_by so the classification is never silent or AI-authored.",
	Assumptions:    []string{"A-stakeholders-care"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-unresolvable-conflict-carries-variants"}},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-02",
	SourceRefs:     []string{},
	DeclOrder:      226,
})

var _ = Requirements.MustRegister("R-unresolvable-conflict-carries-variants", ontology.Requirement{
	ID:             "R-unresolvable-conflict-carries-variants",
	Claim:          "A Conflict unresolvable by amending its member requirements shall carry at least two elaborated behavior variants; the operator presents the variants, the resolver chooses.",
	Owner:          "framework-reviewer",
	Status:         "REJECTED",
	Why:            "REJECTED -- REPLACES split+answered by R-conflict-held-state + R-held-carries-variants + R-variant-choice-is-decision + R-unresolvable-classified-by-human (Wave 3, decided by framework-reviewer 2026-07-02). Both OPEN design questions are now answered: (1) attachment shape -- Variant is a payload field on Conflict.variants (frozen dataclass, anti-RDF, NOT a new graph node), landed via R-held-carries-variants; (2) when a conflict is classified unresolvable-by-members -- this is a human judgment recorded via the HELD lifecycle's decided_by signoff lock (check_held_has_decided_by family), never an AI inference, landed via R-unresolvable-classified-by-human. The original claim's three concerns (variants attach to Conflict; operator presents; resolver chooses) are now separately atomized: R-held-carries-variants (the payload shape), R-conflict-held-state (the lifecycle state that carries it), and R-variant-choice-is-decision (the resolver's choice moving HELD to DECIDED). REJECTED rather than promoted to SETTLED because the original claim's own OPEN(question) is a compound design-question node whose answer is now four separate, atomic, honestly-graded requirements -- keeping the original as a live SETTLED atom would duplicate their claims (R-requirement-claim-is-atomic). — (was: Resolver-approved draft, his idea verbatim 2026-07-02: «ось превращается в сущность, если невозможно разрешить противоречие через изменения в конфликтующих сторонах. Возможно нужно порождать варианты поведения -- т.е не один вариант, а два у каждой сущности. Т.к главное чтобы модель смогла это увидеть, а решать уже с пользователем» (English: 'the axis turns into an entity if the contradiction cannot be resolved through changes in the conflicting parties. Perhaps it is necessary to generate behavior variants -- i.e. not one variant, but two for each entity. Because the main thing is that the model be able to SEE this, and the deciding is then done with the user'). Design not yet done -- recorded as the candidate-missing-capability per R-uncrystallizable-is-missing-type: no code, no new type until the design questions in the OPEN status are answered (attachment shape on Conflict; the unresolvable-by-members classification test).)",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      216,
})

var _ = Requirements.MustRegister("R-variant-choice-is-decision", ontology.Requirement{
	ID:    "R-variant-choice-is-decision",
	Topic: "decision",
	ClaimTexts: ontology.LocalizedText{
		"en": "A derived Requirement shall be spawned from a HELD Conflict only after the resolver's ConflictTransition names the chosen Variant, moving the conflict from HELD to DECIDED.",
		"ru": "Производное требование создаётся из удерживаемого конфликта (HELD) только после того, как ConflictTransition решающего назовёт выбранный вариант и переведёт конфликт из HELD в DECIDED.",
	},
	Owner:          "framework-reviewer",
	Status:         "SETTLED",
	Why:            "The AI presents variants, but only the resolver's decision selects which becomes real. No check can verify that the rationale names one of the variant ids; checks require only that some rationale or derived requirement exists, the rest is resolver review.",
	Assumptions:    []string{"A-stakeholders-care"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-unresolvable-conflict-carries-variants"}},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-02",
	SourceRefs:     []string{},
	DeclOrder:      225,
})

var _ = Requirements.MustRegister("R-conflict-names-its-axis", ontology.Requirement{
	ID:            "R-conflict-names-its-axis",
	Topic:         "conflict",
	Why:           "The axis is what makes conflicts cluster into architectural choices.",
	Assumptions:   []string{"A-stakeholders-care"},
	Relations:     []ontology.Relation{{Kind: "replaces", Target: "R-conflict-structurally-visible"}},
	EnforcedBy:    []string{"check_conflict_has_axis"},
	CreatedAt:     "2026-12-28",
	SettledAt:     "2026-12-28",
	ImplementedBy: []string{"internal/rules/conflict.go:Tension.HasAxis"},
})

var _ = Requirements.MustRegister("R-conflict-names-its-context", ontology.Requirement{
	ID:            "R-conflict-names-its-context",
	Topic:         "conflict",
	Why:           "Without a context the conflict cannot be explained to the person who settles it.",
	Assumptions:   []string{"A-stakeholders-care"},
	Relations:     []ontology.Relation{{Kind: "replaces", Target: "R-conflict-structurally-visible"}},
	EnforcedBy:    []string{"check_conflict_has_context"},
	CreatedAt:     "2026-12-28",
	SettledAt:     "2026-12-28",
	ImplementedBy: []string{"internal/rules/conflict.go:Tension.HasContext"},
})

var _ = Requirements.MustRegister("R-conflict-names-its-resolver", ontology.Requirement{
	ID:            "R-conflict-names-its-resolver",
	Topic:         "conflict",
	Why:           "A tension nobody holds is never settled.",
	Assumptions:   []string{"A-stakeholders-care"},
	Relations:     []ontology.Relation{{Kind: "replaces", Target: "R-conflict-structurally-visible"}},
	EnforcedBy:    []string{"check_conflict_has_resolver"},
	CreatedAt:     "2026-12-28",
	SettledAt:     "2026-12-28",
	ImplementedBy: []string{"internal/rules/conflict.go:Tension.HasResolver"},
})
