package rules

import (
	"slices"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// Reading is one recorded verdict on whether a phrase says what its code does.
type Reading struct {
	ReviewerKind string
	Reviewer     string
	Verdict      string
	Rationale    string
}

// A reading is made by a person or a language model, never by the engine
// not: A reading by the engine, or by an unnamed kind of reader, is refused
func (r Reading) HasReaderKind() bool { return slices.Contains(ReviewerKinds, r.ReviewerKind) }

// A reading names who read
// not: A reading with a blank reader is refused
func (r Reading) HasReader() bool { return !isBlank(r.Reviewer) }

// A reading gives one of the four verdicts: matches, partial, mismatch or cannot judge
// not: A verdict outside this list is refused
func (r Reading) HasVerdict() bool { return slices.Contains(Verdicts, r.Verdict) }

// A reading says why its verdict follows
// not: A reading with a blank reason is refused
func (r Reading) HasReason() bool { return !isBlank(r.Rationale) }

// Verdicts a reader may record. "cannot_judge" is a legitimate answer.
var Verdicts = []string{"matches", "partial", "mismatch", "cannot_judge"}

// ReviewerKinds a reading may name. There is deliberately no "engine".
var ReviewerKinds = []string{"human", "llm"}

// Qualification is what an author says about a requirement that is not simply verified.
type Qualification struct {
	Status    string
	Rationale string
	Profile   string
	Sources   int
}

// An author may call a requirement only unsupported, unreachable or unverified
// not: A verdict that only a run can give, such as verified, is refused
func (q Qualification) IsAuthored() bool {
	return slices.Contains([]string{ontology.CoverageUnsupported, ontology.CoverageUnreachable, ontology.CoverageUnverified}, q.Status)
}

// A coverage qualification gives its reason
// not: A qualification with a blank reason is refused
func (q Qualification) HasRationale() bool { return !isBlank(q.Rationale) }

// A requirement called unreachable names the profile where it cannot be reached
// not: An unreachable qualification with a blank profile is refused
func (q Qualification) NamesProfile() bool {
	return q.Status != ontology.CoverageUnreachable || !isBlank(q.Profile)
}

// A requirement called unsupported or unreachable names at least one source
// not: Such a qualification without a source link is refused
func (q Qualification) NamesSource() bool {
	return !slices.Contains([]string{ontology.CoverageUnsupported, ontology.CoverageUnreachable}, q.Status) || q.Sources > 0
}

// Lacks names the first part the qualification still needs.
func (q Qualification) Lacks() string {
	switch {
	case !q.HasRationale():
		return "a non-empty rationale"
	case !q.NamesProfile():
		return "a profile"
	case !q.NamesSource():
		return "at least one source_link"
	}
	return ""
}

// Introduction is what a domain says about itself in its manifest.
type Introduction struct {
	Purpose  string
	Goals    []string
	Director string
}

// The manifest of a domain states what the domain is for
// not: A manifest with a blank purpose is refused
func (i Introduction) HasPurpose() bool { return !isBlank(i.Purpose) }

// The manifest of a domain states at least one goal
// not: A manifest with no goals, or only blank ones, is refused
func (i Introduction) HasGoal() bool { return !isBlank(strings.Join(i.Goals, "")) }

// The manifest of a domain names who directs it
// not: A manifest with a blank director is refused
func (i Introduction) HasDirector() bool { return !isBlank(i.Director) }

// MarkedPair is the pair a requirement's latest reading was made of, if any,
// and the pair as it is now.
type MarkedPair struct {
	Marked bool
	Read   string
	Now    string
}

// A reading is current while the pair it read is unchanged, stale once the pair changed, and absent until one is recorded
func (p MarkedPair) State() string {
	switch {
	case !p.Marked:
		return ReadingAbsent
	case p.Read == p.Now:
		return ReadingCurrent
	}
	return ReadingStale
}

// What MarkedPair.State answers.
const (
	ReadingAbsent  = "NONE"
	ReadingCurrent = "CURRENT"
	ReadingStale   = "STALE"
)

// Acceptance is the latest acceptance entry of a requirement, the pair it names
// and the pair as it is now.
type Acceptance struct {
	State string
	Named string
	Now   string
}

// The latest acceptance, when signed, holds while it names the current pair and reads as changed otherwise; when it is not signed, or there is none, the rule is not accepted
func (a Acceptance) Standing() string {
	if a.State != ontology.GateSignoffStateSigned {
		return AcceptanceMissing
	}
	if a.Named == a.Now {
		return AcceptanceHeld
	}
	return AcceptanceOutdated
}

// What Acceptance.Standing answers.
const (
	AcceptanceMissing  = "not accepted"
	AcceptanceHeld     = "accepted"
	AcceptanceOutdated = "changed since accepted"
)
