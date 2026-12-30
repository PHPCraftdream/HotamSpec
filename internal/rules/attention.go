package rules

import (
	"slices"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// >>>>> lang=en
// Doubt is an assumption and the number of requirements resting on it.
//
// >>>>> lang=ru
// Doubt — допущение и число требований, которые на нём держатся.
type Doubt struct {
	Status     string
	Dependents int
}

// >>>>> lang=en
// Requirements that must rest on an uncertain assumption before the resolver is asked about it
//
// >>>>> lang=ru
// Сколько требований должно держаться на неопределённом допущении, прежде чем о нём спросят решающего
func (d Doubt) Threshold() int { return DoubtThreshold }

// DoubtThreshold keeps small doubts out of the list of next actions.
const DoubtThreshold = 5

// >>>>> lang=en
// An uncertain assumption with enough requirements resting on it is put before the resolver
// not: An assumption that is not uncertain, or one little rests on, does not interrupt the resolver
//
// >>>>> lang=ru
// Неопределённое допущение, на котором держится достаточно требований, выносится решающему
// not: Допущение, которое не под сомнением или на котором мало что держится, решающего не отвлекает
func (d Doubt) NeedsResolver() bool {
	return d.Status == ontology.AssumptionUNCERTAIN && d.Dependents >= d.Threshold()
}

// >>>>> lang=en
// Footing is an enforced or unenforced requirement and the assumptions it rests on.
//
// >>>>> lang=ru
// Footing — обеспеченное или необеспеченное требование и допущения, на которых оно держится.
type Footing struct {
	Enforcement string
	Rests       []Belief
}

// >>>>> lang=en
// An enforced requirement resting on a dead assumption is stale: its check may guard a wrong rule
// not: A requirement is not stale while its assumptions live, or while nothing enforces it
//
// >>>>> lang=ru
// Обеспеченное требование, которое держится на опровергнутом допущении, устарело: его проверка может охранять неверное правило
// not: Требование не устарело, пока живы его допущения или пока его ничто не обеспечивает
func (f Footing) IsStale() bool { return f.isEnforced() && f.restsOnDead() }

func (f Footing) isEnforced() bool { return f.Enforcement == ontology.EnforcementENFORCED }

func (f Footing) restsOnDead() bool { return slices.ContainsFunc(f.Rests, Belief.isDead) }

func (b Belief) isDead() bool { return b.Status == ontology.AssumptionDEAD }
