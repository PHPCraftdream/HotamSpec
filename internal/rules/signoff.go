package rules

import (
	"slices"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// ChosenWay is the variant a signoff chose and the variants of its conflict.
type ChosenWay struct {
	Chosen   string
	Variants []string
}

// The variant a signoff chose is one of the variants of its conflict
// not: A signoff that chose a variant its conflict does not have is refused
func (c ChosenWay) IsOnRecord() bool { return c.Chosen == "" || slices.Contains(c.Variants, c.Chosen) }

// SignedDecision is the person a conflict names beside the person its signoff names.
type SignedDecision struct {
	Lifecycle string
	DecidedBy string
	SignedBy  string
}

// The signoff of a decided, parked or held conflict names the same person as the conflict
// not: A signoff and a conflict that name different people are refused
func (d SignedDecision) IsConsistent() bool { return !d.isByHuman() || d.SignedBy == d.DecidedBy }

func (d SignedDecision) isByHuman() bool { return Decider{Lifecycle: d.Lifecycle}.isNeeded() }

// Testimony is what a signoff kept in a node's history says, beside the
// stakeholders of the graph.
type Testimony struct {
	DecidedBy    string
	Words        string
	Stakeholders []string
}

// A signoff in a node's history names who decided
// not: A signoff in history without a name is refused
func (t Testimony) NamesDecider() bool { return !isBlank(t.DecidedBy) }

// A signoff in a node's history keeps what the person said
// not: A signoff in history without the words is refused
func (t Testimony) KeepsWords() bool { return !isBlank(t.Words) }

// Missing names the parts the signoff lacks.
func (t Testimony) Missing() []string {
	var missing []string
	if !t.NamesDecider() {
		missing = append(missing, "signoff.decided_by")
	}
	if !t.KeepsWords() {
		missing = append(missing, "signoff.verbatim")
	}
	return missing
}

// The person a signoff in a node's history names is a stakeholder of the graph
// not: A signoff in history by someone the graph does not know is refused
func (t Testimony) IsByStakeholder() bool {
	return isBlank(t.DecidedBy) || slices.Contains(t.Stakeholders, t.DecidedBy)
}

// Standoff is a conflict's state, its requirements and the settled requirements
// of the graph.
type Standoff struct {
	Lifecycle string
	Members   []string
	Settled   []string
}

// No conflict that is only detected or acknowledged stands between two settled requirements of the framework
// not: Two settled requirements in a conflict neither decided, parked nor held open are refused
func (s Standoff) IsConverged() bool { return !s.isUnresolved() || len(s.SettledMembers()) < 2 }

// SettledMembers are the settled requirements of the conflict, sorted, each once.
func (s Standoff) SettledMembers() []string {
	settled := slices.DeleteFunc(slices.Clone(s.Members), func(id string) bool { return !slices.Contains(s.Settled, id) })
	slices.Sort(settled)
	return slices.Compact(settled)
}

func (s Standoff) isUnresolved() bool {
	_, unresolved := ontology.ConflictUnresolvedLifecycle[s.Lifecycle]
	return unresolved
}
