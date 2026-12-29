// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Scope (operator sub-domain projection).
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-backend-scope", ontology.Requirement{
	ID:    "R-backend-scope",
	Topic: "operator",
	ClaimTexts: ontology.LocalizedText{
		"en": "The framework names no target backends: the core (graph/JSON proposals/CLI/Go test suite) stays backend-neutral by construction, and adapting the skin is the adopting agent's own concern.",
		"ru": "Фреймворк не называет целевых сред: ядро (граф, JSON-предложения, CLI, тесты Go) нейтрально к ним по построению, а подстройка оболочки — забота агента, который фреймворк принимает.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Building a backend protocol now would be speculative engineering against hypothetical backends; each adopting agent can adapt the surface itself (resolver verdict 2026-07-02). This is a design stance no check can verify; its checkable part, no third-party imports, is R-core-imports-stdlib-or-hotam-spec-only.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-operator-backend-protocol"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"go.mod"},
	DeclOrder:      74,
})

var _ = Requirements.MustRegister("R-overlap-single-presenter", ontology.Requirement{
	ID:    "R-overlap-single-presenter",
	Topic: "operator",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every node contested by two or more operators' overlapping scope projections shall resolve to exactly one deterministic presenter.",
		"ru": "Для каждого узла, на который претендуют области двух и более операторов, однозначно определяется ровно один представляющий.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A contested node needs one presenter chosen by a stable rule, independent of declaration order: the lexicographically first operator id. No check proves this: the existing one can never report a violation.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-partition-vs-border"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	BlockedOn:      "blocked on a second operator with an overlapping scope (frozen aspect); until then no check can observe two presenters",
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/invariants/scope_process.go", "internal/invariants/all_violations.go"},
	DeclOrder:      229,
})

var _ = Requirements.MustRegister("R-partition-vs-border", ontology.Requirement{
	ID:             "R-partition-vs-border",
	Claim:          "Operator sub-domains shall relate to the parent graph by a single declared discipline (strict partition or declared-border overlap).",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED -- REPLACES R-scope-is-projection + R-scope-overlap-generated + R-overlap-single-presenter. The open question ('strict partition, or overlap on explicitly-declared delegation borders?') presupposed a binary; the actual answer is a third option -- a PROJECTION. Operator sub-domains are neither a strict partition (which would forbid any shared node) nor an ad-hoc declared-border overlap (which would need hand-maintained edge lists); they are a computed, always-current id-set VIEW over the one shared graph (hotam_spec.scope_projection.project_scope), and any overlap between two operators' views is itself computed and rendered visibly (scope_overlap + the generator's OVERLAP block) rather than declared by hand or forbidden outright. A contested node under such an overlap resolves to exactly one deterministic presenter (R-overlap-single-presenter), closing the ambiguity the OPEN question was protecting against without adopting either extreme it named. -- (was: M18. Delegation (R-context-bounded-delegation) needs to know whether shared objects are forbidden (partition) or first-class borders; the two give different drift behavior.)",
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
	DeclOrder:      60,
})

var _ = Requirements.MustRegister("R-scope-is-projection", ontology.Requirement{
	ID:    "R-scope-is-projection",
	Topic: "operator",
	ClaimTexts: ontology.LocalizedText{
		"en": "An operator's sub-domain shall be a computed PROJECTION (an id-set view derived by prefix match over the shared graph), never a copy of any node.",
		"ru": "Поддомен оператора — вычисляемая ПРОЕКЦИЯ (набор id, отобранный по префиксу из общего графа) и никогда не копия узлов.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A strict partition forbids shared objects and so deliberate cross-cutting delegation, while hand-declared borders drift from the graph. A view computed by id prefix copies nothing and cannot fork from the single source.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-partition-vs-border"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestProjectScopeIsIDProjectionNotCopy"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/invariants/scope_process.go", "internal/ontology/operator.go"},
	DeclOrder:      227,
})

var _ = Requirements.MustRegister("R-scope-overlap-generated", ontology.Requirement{
	ID:    "R-scope-overlap-generated",
	Topic: "operator",
	ClaimTexts: ontology.LocalizedText{
		"en": "When two operators' scope projections share a node, the overlap shall be computed (never hidden or silently merged); the rendering of that overlap into a per-operator crystal is deferred until a real second operator exists.",
		"ru": "Когда области двух операторов содержат один узел, пересечение вычисляется, а не скрывается и не сливается молча; показ этого пересечения в кристалле каждого оператора отложен, пока не появится настоящий второй оператор.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A hidden or silently merged overlap would let two operators treat one node as solely theirs. The overlap is computed today; there is no per-agent crystal to render it into while only one operator exists.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-partition-vs-border"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestScopeOverlapNodeIDs_DeterministicIntersection"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/invariants/scope_process.go", "internal/generator/glossary_terms_data.go"},
	DeclOrder:      228,
})
