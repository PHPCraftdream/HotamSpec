package ontology

// DeclaresConformance reports whether any rule/case or conformance-owned field
// is present: the trigger of the conformance audit.
func (g *Graph) DeclaresConformance() bool {
	if g == nil {
		return false
	}
	if config := g.Conformance; config != nil {
		if config.RuleCases || len(config.Clauses) > 0 || len(config.Profiles) > 0 || len(config.Compositions) > 0 {
			return true
		}
	}
	for _, requirement := range g.Requirements {
		if requirement.AtomKind != "" || len(requirement.Cases) > 0 || len(requirement.ClauseLinks) > 0 ||
			requirement.Strength != "" || requirement.Applicability != nil || len(requirement.Precedence) > 0 {
			return true
		}
	}
	return false
}

// PublishesEvidence reports whether gen-spec writes evidence pages: for every
// domain with conformance data, unless conformance.evidence_pages is false.
// `hotam evidence` prints the same on demand either way.
func (g *Graph) PublishesEvidence() bool {
	if g.Conformance != nil && g.Conformance.EvidencePages != nil && !*g.Conformance.EvidencePages {
		return false
	}
	return g.DeclaresConformance()
}
