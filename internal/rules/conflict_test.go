package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

// yes and no make one example of a rule from the object it is asked about.
func yes(id string, object any) []canon.Evidence {
	return []canon.Evidence{canon.WithCase(canon.CaseContext{ID: id}), canon.WithInput(object)}
}

func no(id string, object any) []canon.Evidence { return append(yes(id, object), canon.Expect(false)) }

func TestTensionHasAxis(t *testing.T) {
	named := Tension{Axis: "speed-vs-rigor"}
	blank := Tension{Axis: " ", Context: "the first release"}
	canon.Holds(t, named.HasAxis, yes("tension-with-axis", named)...)
	canon.Holds(t, blank.HasAxis, no("tension-blank-axis", blank)...)
}

func TestTensionHasContext(t *testing.T) {
	named := Tension{Context: "the first release"}
	blank := Tension{Axis: "speed-vs-rigor", Context: " "}
	canon.Holds(t, named.HasContext, yes("tension-with-context", named)...)
	canon.Holds(t, blank.HasContext, no("tension-blank-context", blank)...)
}

func TestTensionHasResolver(t *testing.T) {
	named := Tension{Resolver: "carol"}
	missing := Tension{Axis: "speed-vs-rigor", Context: "the first release"}
	canon.Holds(t, named.HasResolver, yes("tension-with-resolver", named)...)
	canon.Holds(t, missing.HasResolver, no("tension-no-resolver", missing)...)
}

func TestSidesAreAtLeastTwo(t *testing.T) {
	two := Sides{Members: []string{"R-ship-fast", "R-verify-all"}}
	same := Sides{Members: []string{"R-ship-fast", "R-ship-fast"}}
	one := Sides{Members: []string{"R-ship-fast"}}
	none := Sides{}
	canon.Holds(t, two.AreAtLeastTwo, yes("sides-two", two)...)
	canon.Holds(t, same.AreAtLeastTwo, no("sides-same-twice", same)...)
	canon.Holds(t, one.AreAtLeastTwo, no("sides-one", one)...)
	canon.Holds(t, none.AreAtLeastTwo, no("sides-none", none)...)
}

func TestAxisChoiceIsDeclared(t *testing.T) {
	known := AxisChoice{Axis: "speed-vs-rigor", Declared: []string{"cost-vs-quality", "speed-vs-rigor"}}
	unknown := AxisChoice{Axis: "fast-vs-careful", Declared: []string{"cost-vs-quality", "speed-vs-rigor"}}
	canon.Holds(t, known.IsDeclared, yes("axis-declared", known)...)
	canon.Holds(t, unknown.IsDeclared, no("axis-invented", unknown)...)
}

func TestIdentityIsDerived(t *testing.T) {
	derived := Identity{ID: "C-0e8eb1bb", Axis: "speed-vs-rigor", Context: "first release cadence"}
	byHand := Identity{ID: "C-00000001", Axis: "speed-vs-rigor", Context: "first release cadence"}
	canon.Holds(t, derived.IsDerived, yes("identity-derived", derived)...)
	canon.Holds(t, byHand.IsDerived, no("identity-by-hand", byHand)...)
}

func TestJudgeIsOutside(t *testing.T) {
	outsider := Judge{Person: "carol", MemberOwners: []string{"alice", "bob"}}
	owner := Judge{Person: "alice", MemberOwners: []string{"alice", "bob"}}
	canon.Holds(t, outsider.IsOutside, yes("judge-outsider", outsider)...)
	canon.Holds(t, owner.IsOutside, no("judge-owns-a-side", owner)...)
}

func TestActingJudgeIsOutside(t *testing.T) {
	outsider := ActingJudge{Resolver: "OP-carol", MemberOperators: []string{"OP-alice"}}
	self := ActingJudge{Resolver: "OP-alice", MemberOperators: []string{"OP-alice"}}
	canon.Holds(t, outsider.IsOutside, yes("operator-outsider", outsider)...)
	canon.Holds(t, self.IsOutside, no("operator-approves-itself", self)...)
}

func TestOutcomeIsJustified(t *testing.T) {
	reasoned := Outcome{Lifecycle: "DECIDED(ship weekly)"}
	derived := Outcome{Lifecycle: "DECIDED", Derived: []string{"R-ship-weekly"}}
	undecided := Outcome{Lifecycle: "DETECTED"}
	silent := Outcome{Lifecycle: "DECIDED"}
	empty := Outcome{Lifecycle: "DECIDED( )"}
	bare := Outcome{Lifecycle: "DECIDED: ship weekly"}
	canon.Holds(t, reasoned.IsJustified, yes("outcome-with-reason", reasoned)...)
	canon.Holds(t, derived.IsJustified, yes("outcome-with-derived", derived)...)
	canon.Holds(t, undecided.IsJustified, yes("outcome-not-decided-yet", undecided)...)
	canon.Holds(t, silent.IsJustified, no("outcome-silent", silent)...)
	canon.Holds(t, empty.IsJustified, no("outcome-empty-reason", empty)...)
	canon.Holds(t, bare.IsJustified, no("outcome-reason-without-parentheses", bare)...)
}

func TestDeciderIsNamed(t *testing.T) {
	decided := Decider{Lifecycle: "DECIDED(ship weekly)", DecidedBy: "carol"}
	undecided := Decider{Lifecycle: "ACKNOWLEDGED"}
	nobodyDecided := Decider{Lifecycle: "DECIDED(ship weekly)"}
	nobodyParked := Decider{Lifecycle: "REVISIT_WHEN(a defect ships)"}
	nobodyHolds := Decider{Lifecycle: "HELD(both sides stand)"}
	blankName := Decider{Lifecycle: "DECIDED(ship weekly)", DecidedBy: " "}
	canon.Holds(t, decided.IsNamed, yes("decider-named", decided)...)
	canon.Holds(t, undecided.IsNamed, yes("decider-not-needed-yet", undecided)...)
	canon.Holds(t, nobodyDecided.IsNamed, no("decider-missing-decided", nobodyDecided)...)
	canon.Holds(t, blankName.IsNamed, no("decider-blank-name", blankName)...)
	canon.Holds(t, nobodyParked.IsNamed, no("decider-missing-parked", nobodyParked)...)
	canon.Holds(t, nobodyHolds.IsNamed, no("decider-missing-held", nobodyHolds)...)
}

func TestDeciderIsKnown(t *testing.T) {
	known := Decider{Lifecycle: "DECIDED(ship weekly)", DecidedBy: "carol", Stakeholders: []string{"alice", "carol"}}
	stranger := Decider{Lifecycle: "DECIDED(ship weekly)", DecidedBy: "mallory", Stakeholders: []string{"alice", "carol"}}
	unnamed := Decider{Lifecycle: "DECIDED(ship weekly)", Stakeholders: []string{"alice", "carol"}}
	undecided := Decider{Lifecycle: "DETECTED", DecidedBy: "mallory", Stakeholders: []string{"alice", "carol"}}
	strangerHolds := Decider{Lifecycle: "HELD(both sides stand)", DecidedBy: "mallory", Stakeholders: []string{"alice", "carol"}}
	canon.Holds(t, known.IsKnown, yes("decider-stakeholder", known)...)
	canon.Holds(t, unnamed.IsKnown, yes("decider-names-nobody", unnamed)...)
	canon.Holds(t, undecided.IsKnown, yes("decider-stranger-before-a-decision", undecided)...)
	canon.Holds(t, stranger.IsKnown, no("decider-stranger", stranger)...)
	canon.Holds(t, strangerHolds.IsKnown, no("decider-stranger-holds", strangerHolds)...)
}

func TestChoiceIsOpen(t *testing.T) {
	two := Choice{Lifecycle: "HELD(both sides stand)", Variants: []string{"V-weekly", "V-daily"}}
	notHeld := Choice{Lifecycle: "DETECTED"}
	one := Choice{Lifecycle: "HELD(both sides stand)", Variants: []string{"V-weekly"}}
	same := Choice{Lifecycle: "HELD(both sides stand)", Variants: []string{"V-weekly", "V-weekly"}}
	none := Choice{Lifecycle: "HELD(both sides stand)"}
	canon.Holds(t, two.IsOpen, yes("choice-two-ways", two)...)
	canon.Holds(t, notHeld.IsOpen, yes("choice-not-held", notHeld)...)
	canon.Holds(t, one.IsOpen, no("choice-one-way", one)...)
	canon.Holds(t, same.IsOpen, no("choice-same-way-twice", same)...)
	canon.Holds(t, none.IsOpen, no("choice-no-way", none)...)
	repeated := Choice{Lifecycle: "HELD(both sides stand)", Variants: []string{"V-weekly", "V-daily", "V-weekly"}}
	canon.Holds(t, repeated.IsOpen, no("choice-one-way-repeated", repeated)...)
}

func TestStageIsConflictStage(t *testing.T) {
	detected, acknowledged := Stage{"DETECTED"}, Stage{"ACKNOWLEDGED"}
	decided, held, parked := Stage{"DECIDED(ship weekly)"}, Stage{"HELD(both sides stand)"}, Stage{"REVISIT_WHEN(a defect ships)"}
	unknown := Stage{"CLOSED"}
	canon.Holds(t, detected.IsConflictStage, yes("stage-detected", detected)...)
	canon.Holds(t, acknowledged.IsConflictStage, yes("stage-acknowledged", acknowledged)...)
	canon.Holds(t, decided.IsConflictStage, yes("stage-decided", decided)...)
	canon.Holds(t, held.IsConflictStage, yes("stage-held", held)...)
	canon.Holds(t, parked.IsConflictStage, yes("stage-parked", parked)...)
	canon.Holds(t, unknown.IsConflictStage, no("stage-unknown", unknown)...)
}
