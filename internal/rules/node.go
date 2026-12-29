package rules

import (
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// >>>>> lang=en
// Anchor is the id of a node beside the kind of the node.
//
// >>>>> lang=ru
// Anchor — id узла рядом с видом этого узла.
type Anchor struct {
	Kind string
	ID   string
}

// >>>>> lang=en
// The id of a node begins with the prefix of its kind
// not: An id without the prefix of its kind is refused
//
// >>>>> lang=ru
// Id узла начинается с префикса его вида
// not: Id без префикса своего вида отвергается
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

// >>>>> lang=en
// Belief is the status of an assumption.
//
// >>>>> lang=ru
// Belief — статус допущения.
type Belief struct {
	Status string
}

// >>>>> lang=en
// An assumption holds, is uncertain, is dead, or is an aim being worked toward
// not: An assumption in any other status is refused
//
// >>>>> lang=ru
// Допущение подтверждено, неопределённо, опровергнуто или служит целью, к которой идут
// not: Допущение в любом другом статусе отвергается
func (b Belief) IsKnown() bool {
	_, known := ontology.AssumptionStates[b.Status]
	return known
}

// >>>>> lang=en
// Formula is the machine check written beside an assumption, if any.
//
// >>>>> lang=ru
// Formula — машинная проверка, записанная рядом с допущением, если она есть.
type Formula struct {
	Written bool
	Text    string
}

// >>>>> lang=en
// A machine check of an assumption is either absent or not blank; the engine does not run it
// not: A blank machine check only looks like a check
//
// >>>>> lang=ru
// Машинной проверки у допущения либо нет, либо она не пуста; движок её не запускает
// not: Пустая машинная проверка только похожа на проверку
func (f Formula) IsAbsentOrReal() bool { return !f.Written || !isBlank(f.Text) }
