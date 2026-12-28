package rules

import (
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// Anchor is the id of a node beside the kind of the node.
type Anchor struct {
	Kind string
	ID   string
}

// The id of a node begins with the prefix of its kind
// not: An id without the prefix of its kind is refused
func (a Anchor) NamesItsKind() bool {
	prefix, known := AnchorPrefixes[a.Kind]
	return known && strings.HasPrefix(a.ID, prefix)
}

// AnchorPrefixes are the prefixes by kind of node.
var AnchorPrefixes = map[string]string{
	"Requirement": "R-",
	"Assumption":  "A-",
	"Conflict":    "C-",
	"Variant":     "V-",
	"Operator":    "OP-",
	"Process":     "PR-",
	"Goal":        "GOAL-",
	"Entity":      "ENT-",
}

// Belief is the status of an assumption.
type Belief struct {
	Status string
}

// An assumption holds, is uncertain, is dead, or is an aim being worked toward
// not: An assumption in any other status is refused
func (b Belief) IsKnown() bool {
	_, known := ontology.AssumptionStates[b.Status]
	return known
}

// Formula is the machine check written beside an assumption, if any.
type Formula struct {
	Written bool
	Text    string
}

// A machine check of an assumption is either absent or not blank; the engine does not run it
// not: A blank machine check only looks like a check
func (f Formula) IsAbsentOrReal() bool { return !f.Written || !isBlank(f.Text) }
