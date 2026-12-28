package rules

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

// Doubt is an assumption and the number of requirements resting on it.
type Doubt struct {
	Status     string
	Dependents int
}

// Requirements that must rest on an uncertain assumption before the resolver is asked about it
func (d Doubt) Threshold() int { return DoubtThreshold }

// DoubtThreshold keeps small doubts out of the list of next actions.
const DoubtThreshold = 5

// An uncertain assumption with enough requirements resting on it is put before the resolver
// not: An assumption that is not uncertain, or one little rests on, does not interrupt the resolver
func (d Doubt) NeedsResolver() bool {
	return d.Status == ontology.AssumptionUNCERTAIN && d.Dependents >= d.Threshold()
}

// Footing is an enforced or unenforced requirement and the assumptions it rests on.
type Footing struct {
	Enforcement string
	Rests       []Belief
}

// An enforced requirement resting on a dead assumption is stale: its check may guard a wrong rule
// not: A requirement is not stale while its assumptions live, or while nothing enforces it
func (f Footing) IsStale() bool { return f.isEnforced() && f.restsOnDead() }

func (f Footing) isEnforced() bool { return f.Enforcement == ontology.EnforcementENFORCED }

func (f Footing) restsOnDead() bool {
	for _, belief := range f.Rests {
		if belief.Status == ontology.AssumptionDEAD {
			return true
		}
	}
	return false
}
