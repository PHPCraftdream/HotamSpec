package rules

import (
	"regexp"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// Placement is a requirement's status and whether it describes the framework's own machinery.
type Placement struct {
	Status   string
	Plumbing bool
}

// The constitution index holds the settled requirements that are not framework plumbing
// not: An unsettled or plumbing requirement is not in the constitution index
func (p Placement) IsIndexed() bool { return p.isSettled() && !p.Plumbing }

// A settled requirement of framework plumbing is listed on the framework invariants page
// not: An unsettled or business requirement is not on the framework invariants page
func (p Placement) IsFrameworkInvariant() bool { return p.isSettled() && p.Plumbing }

func (p Placement) isSettled() bool { return p.Status == ontology.StatusSETTLED }

// Rejection is a requirement's status, its recorded why and the requirements replacing it.
type Rejection struct {
	Status     string
	Why        string
	Successors []string
}

// A rejected requirement with a known replacement is surfaced as recently rejected
// not: A requirement not rejected, or with no recorded replacement, is not surfaced as recently rejected
func (r Rejection) IsSurfaced() bool {
	return r.Status == ontology.StatusREJECTED && (len(r.Successors) > 0 || r.HasReplacesMarker())
}

// HasReplacesMarker finds "REJECTED - REPLACES" written with any dash.
func (r Rejection) HasReplacesMarker() bool { return replacesMarker.MatchString(r.Why) }

var replacesMarker = regexp.MustCompile(`REJECTED\s*(?:—|–|--|-)\s*REPLACES`)

// Discard is the status of a requirement.
type Discard struct {
	Status string
}

// The history keeps every rejected requirement
// not: A requirement that was not rejected is not part of the history
func (d Discard) IsHistory() bool { return d.Status == ontology.StatusREJECTED }

// Ruling is the lifecycle text of a conflict.
type Ruling struct {
	Lifecycle string
}

// The history keeps every conflict that was decided or parked until a named condition
// not: A conflict neither decided nor parked is not part of the history
func (r Ruling) IsHistory() bool { return r.IsDecided() || r.IsParked() }

func (r Ruling) IsDecided() bool {
	return strings.HasPrefix(r.Lifecycle, ontology.ConflictDECIDEDPrefix)
}

func (r Ruling) IsParked() bool {
	return strings.HasPrefix(r.Lifecycle, ontology.ConflictREVISITPrefix)
}
