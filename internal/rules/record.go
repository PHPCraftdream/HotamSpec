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

// A reading names the person or model that read, one of the known verdicts and why it follows
// not: A reading by the engine, without a known verdict or without a reason is refused
func (r Reading) IsComplete() bool {
	return r.HasReaderKind() && r.HasReader() && r.HasVerdict() && r.HasReason()
}

func (r Reading) HasReaderKind() bool { return slices.Contains(ReviewerKinds, r.ReviewerKind) }

func (r Reading) HasReader() bool { return !isBlank(r.Reviewer) }

func (r Reading) HasVerdict() bool { return slices.Contains(Verdicts, r.Verdict) }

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

// An author may call a requirement unsupported, unreachable or unverified, with a reason; the first two name their source, and unreachable its profile
// not: A verdict only a run can give, or a qualification without its reason, source or profile, is refused
func (q Qualification) IsJustified() bool { return q.IsAuthored() && q.Lacks() == "" }

func (q Qualification) IsAuthored() bool {
	return slices.Contains([]string{ontology.CoverageUnsupported, ontology.CoverageUnreachable, ontology.CoverageUnverified}, q.Status)
}

// Lacks names the first part the qualification still needs.
func (q Qualification) Lacks() string {
	switch {
	case isBlank(q.Rationale):
		return "a non-empty rationale"
	case q.Status == ontology.CoverageUnreachable && isBlank(q.Profile):
		return "a profile"
	case q.Status != ontology.CoverageUnverified && q.Sources == 0:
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

// The manifest of a domain states its purpose, at least one goal and who directs it
// not: A manifest without a purpose, a goal or a director is refused
func (i Introduction) IsComplete() bool { return i.HasPurpose() && i.HasGoal() && i.HasDirector() }

func (i Introduction) HasPurpose() bool { return !isBlank(i.Purpose) }

func (i Introduction) HasGoal() bool { return !isBlank(strings.Join(i.Goals, "")) }

func (i Introduction) HasDirector() bool { return !isBlank(i.Director) }
