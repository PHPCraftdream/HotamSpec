package invariants

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/methodology"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/rules"
)

const constitutingConvergenceAtom = "R-constituting-requirements-converge"

func tensionOf(c ontology.Conflict) rules.Tension {
	return rules.Tension{Axis: c.Axis, Context: c.Context, Resolver: c.Resolver}
}

func checkConflictHasAxis(g *ontology.Graph) []Violation {
	var out []Violation
	for _, c := range g.Conflicts {
		if !tensionOf(c).HasAxis() {
			out = append(out, Violation{
				Check:   "check_conflict_has_axis",
				ID:      c.ID,
				Message: "conflict has no tension axis (along WHAT do they diverge?)",
			})
		}
	}
	return out
}

var _ = All.MustRegister("check_conflict_has_axis", Invariant{
	Name:  "check_conflict_has_axis",
	Canon: methodology.Conflict,
	Claim: "every Conflict carries a non-empty axis.",
	Rule: "Conflict.axis MUST be a non-empty string. An axis-less conflict is not a connector node — it does not name " +
		"the tension dimension it mediates.",
	Why:   "the axis is what makes conflicts cluster into architectural choices; an axis-less conflict is invisible in any cluster view.",
	Check: checkConflictHasAxis,
})

func checkConflictHasContext(g *ontology.Graph) []Violation {
	var out []Violation
	for _, c := range g.Conflicts {
		if !tensionOf(c).HasContext() {
			out = append(out, Violation{
				Check:   "check_conflict_has_context",
				ID:      c.ID,
				Message: "conflict has no context (in WHICH scenario do they collide?)",
			})
		}
	}
	return out
}

var _ = All.MustRegister("check_conflict_has_context", Invariant{
	Name:  "check_conflict_has_context",
	Canon: methodology.Conflict,
	Claim: "every Conflict carries a non-empty context.",
	Rule: "Conflict.context MUST be a non-empty string describing the scenario where the two requirements collide. " +
		"A context-less conflict has no scenario and cannot be communicated to a resolver.",
	Why:   "without a context the conflict cannot be communicated to a resolver or a domain user in a way that enables resolution.",
	Check: checkConflictHasContext,
})

func checkConflictHasResolver(g *ontology.Graph) []Violation {
	var out []Violation
	for _, c := range g.Conflicts {
		if !tensionOf(c).HasResolver() {
			out = append(out, Violation{
				Check:   "check_conflict_has_resolver",
				ID:      c.ID,
				Message: "conflict has no resolver (WHO holds this tension?)",
			})
		}
	}
	return out
}

var _ = All.MustRegister("check_conflict_has_resolver", Invariant{
	Name:  "check_conflict_has_resolver",
	Canon: methodology.Conflict,
	Claim: "every Conflict carries a non-empty resolver.",
	Rule: "Conflict.resolver MUST be a non-empty string. A resolverless conflict has no holder — the tension is invisible " +
		"to the methodology.",
	Why: "this is the structural definition of 'the contradiction is visible'. A resolverless conflict is exactly an " +
		"invisible contradiction — the hard boundary (R-ai-presents-not-decides) requires a named outside party.",
	Check: checkConflictHasResolver,
})

func checkConflictHasAxisContextResolver(g *ontology.Graph) []Violation {
	var out []Violation
	out = append(out, checkConflictHasAxis(g)...)
	out = append(out, checkConflictHasContext(g)...)
	out = append(out, checkConflictHasResolver(g)...)
	return out
}

var _ = All.MustRegister("check_conflict_has_axis_context_resolver", Invariant{
	Name:  "check_conflict_has_axis_context_resolver",
	Canon: methodology.Conflict,
	Claim: "every Conflict carries a non-empty axis, context, resolver (thin delegator).",
	Rule:  "axis, context and resolver MUST all be non-empty. These three are the knowledge that belongs to neither member.",
	Why: "this is the structural definition of 'the contradiction is visible'. An axis-less or resolverless conflict is " +
		"exactly an invisible contradiction. This is a THIN DELEGATOR — calls the three atomic sub-checks and concatenates.",
	Check:       checkConflictHasAxisContextResolver,
	IsDelegator: true,
})

func checkConflictMinTwoMembers(g *ontology.Graph) []Violation {
	var out []Violation
	for _, c := range g.Conflicts {
		if !(rules.Sides{Members: c.Members}).AreAtLeastTwo() {
			out = append(out, Violation{
				Check:   "check_conflict_min_two_members",
				ID:      c.ID,
				Message: "conflict needs >= 2 distinct member requirements",
			})
		}
	}
	return out
}

var _ = All.MustRegister("check_conflict_min_two_members", Invariant{
	Name:  "check_conflict_min_two_members",
	Canon: methodology.Conflict,
	Claim: "every Conflict mediates >= 2 distinct requirements.",
	Rule:  "members MUST contain at least two DISTINCT Requirement ids. A conflict with fewer is not a tension between parties.",
	Why: "a connector node connects; with one (or zero) members there is nothing to hold between, and clustering/lineage " +
		"become meaningless.",
	Check: checkConflictMinTwoMembers,
})

// MayStartDecided reports whether a new conflict between members has no other way
// in than already decided: the framework's own spec refuses an open one between two
// of its settled requirements.
func MayStartDecided(g *ontology.Graph, members []string) bool {
	settled, convergent := convergentRequirements(g)
	return convergent && !(rules.Standoff{Lifecycle: ontology.ConflictDETECTED, Members: members, Settled: settled}).IsConverged()
}

// convergentRequirements are the settled requirements of the framework's own spec,
// once it asks that they agree; false in any other graph.
func convergentRequirements(g *ontology.Graph) (settled []string, convergent bool) {
	if !g.SelfHosting {
		return nil, false
	}
	for _, r := range g.Requirements {
		if r.Status == ontology.StatusSETTLED {
			settled = append(settled, r.ID)
		}
	}
	return settled, slices.Contains(settled, constitutingConvergenceAtom)
}

func checkConstitutingNotInUnresolvedConflict(g *ontology.Graph) []Violation {
	settled, convergent := convergentRequirements(g)
	if !convergent {
		return nil
	}
	var out []Violation
	for _, c := range g.Conflicts {
		standoff := rules.Standoff{Lifecycle: c.Lifecycle, Members: c.Members, Settled: settled}
		if !standoff.IsConverged() {
			out = append(out, Violation{
				Check: "check_constituting_not_in_unresolved_conflict",
				ID:    c.ID,
				Message: fmt.Sprintf(
					"conflict %q (%s) holds >= 2 SETTLED constituting atoms (%s) as an UNRESOLVED contradiction while the "+
						"CONSTITUTION presents them as settled truth — resolver must resolve it (DECIDED / REVISIT_WHEN) "+
						"or the members must not both be SETTLED (R-constituting-requirements-converge).",
					c.ID, c.Lifecycle, strings.Join(standoff.SettledMembers(), ", ")),
			})
		}
	}
	return out
}

var _ = All.MustRegister("check_constituting_not_in_unresolved_conflict", Invariant{
	Name:  "check_constituting_not_in_unresolved_conflict",
	Canon: methodology.Requirement,
	Claim: "every conflict of the self-host graph passes rules.Standoff.IsConverged.",
	Rule:  "in the self-host graph, for each Conflict, rules.Standoff.IsConverged over its members and the SETTLED Requirements.",
	Why: "scoped to the self-host graph (FRAMEWORK_SCOPED, gated on g.self_hosting): a business domain's DETECTED " +
		"conflict with SETTLED members is NORMAL life — the tension has been found and is awaiting its resolver, which is " +
		"exactly what the methodology is for.",
	Check: checkConstitutingNotInUnresolvedConflict,
})

func checkAxisInRegistry(g *ontology.Graph) []Violation {
	declared := slices.Collect(maps.Keys(ontology.AxisSlugs(g)))
	var out []Violation
	for _, c := range g.Conflicts {
		if c.Axis == "" {
			continue
		}
		if !(rules.AxisChoice{Axis: c.Axis, Declared: declared}).IsDeclared() {
			out = append(out, Violation{
				Check:   "check_axis_in_registry",
				ID:      c.ID,
				Message: fmt.Sprintf("axis %q is not in the controlled vocabulary (add it to the graph's `axes` tuple or pick an existing slug)", c.Axis),
			})
		}
	}
	return out
}

var _ = All.MustRegister("check_axis_in_registry", Invariant{
	Name:  "check_axis_in_registry",
	Canon: methodology.Axis,
	Claim: "every Conflict.axis is a slug in the graph's vocabulary.",
	Rule: "Conflict.axis MUST be in axis_slugs(g) — i.e. the slug of some Axis in TensionGraph.axes. An unknown or " +
		"ad-hoc axis is rejected so conflicts CLUSTER.",
	Why: "clustering by axis is how a node-graph reveals an architectural choice; free-text axes would fragment the " +
		"cluster and hide it. Since the framework is content-free, the per-domain vocabulary lives on the graph itself.",
	Check: checkAxisInRegistry,
})

func checkConflictIDMatchesIdentity(g *ontology.Graph) []Violation {
	var out []Violation
	for _, c := range g.Conflicts {
		if c.Axis == "" || c.Context == "" {
			continue
		}
		identity := rules.Identity{ID: c.ID, Axis: c.Axis, Context: c.Context}
		if !identity.IsDerived() {
			out = append(out, Violation{
				Check:   "check_conflict_id_matches_identity",
				ID:      c.ID,
				Message: fmt.Sprintf("conflict id should be %q (= conflict_identity(axis, context))", identity.Expected()),
			})
		}
	}
	return out
}

var _ = All.MustRegister("check_conflict_id_matches_identity", Invariant{
	Name:  "check_conflict_id_matches_identity",
	Canon: methodology.Conflict,
	Claim: "id == conflict_identity(axis, context).",
	Rule: "a Conflict's id MUST be the deterministic hash of (axis, context). A hand-written id is rejected so the " +
		"node's identity tracks its TENSION, not its members, and survives member renaming/splitting.",
	Why:   "identity-from-tension is what makes the same conflict survive churn and keeps clustering stable; a free id would let the node drift from its meaning.",
	Check: checkConflictIDMatchesIdentity,
})

func requirementOwnerMap(g *ontology.Graph) map[string]string {
	out := make(map[string]string, len(g.Requirements))
	for _, r := range g.Requirements {
		out[r.ID] = r.Owner
	}
	return out
}

// memberOwners lists the owners of the conflict's requirements.
func memberOwners(c ontology.Conflict, ownerOf map[string]string) []string {
	var owners []string
	for _, m := range c.Members {
		if owner, ok := ownerOf[m]; ok {
			owners = append(owners, owner)
		}
	}
	return owners
}

func checkResolverNotAMemberOwner(g *ontology.Graph) []Violation {
	ownerOf := requirementOwnerMap(g)
	var out []Violation
	for _, c := range g.Conflicts {
		if !(rules.Judge{Person: c.Resolver, MemberOwners: memberOwners(c, ownerOf)}).IsOutside() {
			out = append(out, Violation{
				Check:   "check_resolver_not_a_member_owner",
				ID:      c.ID,
				Message: fmt.Sprintf("resolver %q also owns a member requirement; a conflict must be resolvered from outside its members", c.Resolver),
			})
		}
	}
	return out
}

var _ = All.MustRegister("check_resolver_not_a_member_owner", Invariant{
	Name:  "check_resolver_not_a_member_owner",
	Canon: methodology.Conflict,
	Claim: "resolver is not the owner of any member.",
	Rule: "Conflict.resolver MUST NOT equal the owner of any member Requirement. A conflict lives BETWEEN stakeholders; " +
		"if the resolver owned a side, the tension would be judged by an interested party and quietly resolved in their favor.",
	Why: "this is the hard boundary made structural: it is the same principle as the AI never closing a conflict silently — " +
		"the holder of the tension must be a party who does not own either claim, or invisibility returns.",
	Check: checkResolverNotAMemberOwner,
})

func checkOpenHasQuestion(g *ontology.Graph) []Violation {
	var out []Violation
	for _, r := range g.Requirements {
		if !(rules.Question{Status: r.Status}).IsStated() {
			out = append(out, Violation{
				Check:   "check_open_has_question",
				ID:      r.ID,
				Message: "OPEN requirement must state a non-empty question: status = 'OPEN(<question>)'",
			})
		}
	}
	return out
}

var _ = All.MustRegister("check_open_has_question", Invariant{
	Name:  "check_open_has_question",
	Canon: methodology.Requirement,
	Claim: "an OPEN requirement carries a non-empty question.",
	Rule: "if status starts with \"OPEN\", it MUST be of the form \"OPEN(<question>)\" with a non-empty question. An OPEN " +
		"with no question is a hole nobody can act on — invisible openness.",
	Why: "the harness and OPEN.md surface open holes by their question; an empty question gives the resolver nothing to " +
		"decide, defeating the point of marking it open at all.",
	Check: checkOpenHasQuestion,
})
