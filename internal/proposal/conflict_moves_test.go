package proposal

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func conflictIn(t *testing.T, path string) ontology.Conflict {
	t.Helper()
	return reload(t, path).Conflicts[0]
}

// baseConflictGraph is baseGraph with its conflict in another state.
func baseConflictGraph(t *testing.T, lifecycle string, variants ...ontology.Variant) (path, id string) {
	t.Helper()
	g := baseGraph()
	c := &g.Conflicts[0]
	c.Lifecycle, c.Variants = lifecycle, variants
	if c.IsSigned() {
		c.DecidedBy, c.DecidedAt = "outsider", "2026-01-02"
		c.Signoff = &ontology.Signoff{DecidedBy: "outsider", Date: "2026-01-02", Verbatim: "so be it", Instrument: "personal"}
	}
	return writeTempGraph(t, g), c.ID
}

func TestConflictMovesFollowItsLifecycle(t *testing.T) {
	t.Parallel()
	a, b, other := ontology.Variant{ID: "V-A", Behavior: "a"}, ontology.Variant{ID: "V-B", Behavior: "b"}, ontology.Variant{ID: "V-C", Behavior: "c"}
	move := func(to string) ProposedConflictTransition {
		return ProposedConflictTransition{NewLifecycle: to, DecidedBy: "outsider", Verbatim: "yes"}
	}
	with := func(p ProposedConflictTransition, change func(*ProposedConflictTransition)) ProposedConflictTransition {
		change(&p)
		return p
	}
	choose := func(id string, variants ...ontology.Variant) func(*ProposedConflictTransition) {
		return func(p *ProposedConflictTransition) { p.ChosenVariant, p.Variants = id, variants }
	}
	for name, c := range map[string]struct {
		from string
		move ProposedConflictTransition
		want string
	}{
		"acknowledge":                       {"DETECTED", ProposedConflictTransition{NewLifecycle: "ACKNOWLEDGED"}, ""},
		"park without acknowledging":        {"DETECTED", move("REVISIT_WHEN(launch)"), "cannot go to REVISIT_WHEN; from there it goes to ACKNOWLEDGED"},
		"decide without acknowledging":      {"DETECTED", move("DECIDED(a)"), "cannot go to DECIDED"},
		"park with a condition":             {"ACKNOWLEDGED", move("REVISIT_WHEN(launch)"), ""},
		"park with a marker":                {"ACKNOWLEDGED", with(move("REVISIT_WHEN"), func(p *ProposedConflictTransition) { p.RevisitMarker = "launch" }), ""},
		"park for good":                     {"ACKNOWLEDGED", move("REVISIT_WHEN"), "needs the condition"},
		"park with an empty condition":      {"ACKNOWLEDGED", move("REVISIT_WHEN( )"), "needs the condition"},
		"decide":                            {"ACKNOWLEDGED", move("DECIDED(a)"), ""},
		"word the decision anew":            {"DECIDED(a)", move("DECIDED(b)"), ""},
		"park a decision":                   {"DECIDED(a)", move("REVISIT_WHEN(launch)"), "cannot go to REVISIT_WHEN"},
		"a condition left open":             {"ACKNOWLEDGED", move("REVISIT_WHEN(launch"), "does not close it"},
		"hold between others":               {"HELD(wait)", with(move("HELD(wait)"), choose("", other, a)), "reopen it as DETECTED first"},
		"hold, one reworded":                {"HELD(wait)", with(move("HELD(wait)"), choose("", a, ontology.Variant{ID: "V-B", Behavior: "c"})), "reopen it as DETECTED first"},
		"hold on":                           {"HELD(wait)", with(move("HELD(longer)"), choose("", a, b)), ""},
		"reopen with the old reason":        {"DECIDED(a)", ProposedConflictTransition{NewLifecycle: "DETECTED", Derived: []string{"R-3"}}, "which is no decision"},
		"reopen with the old marker":        {"DECIDED(a)", ProposedConflictTransition{NewLifecycle: "DETECTED", RevisitMarker: "launch"}, "which is no decision"},
		"no such state":                     {"ACKNOWLEDGED", move("CLOSED"), "no state of a conflict"},
		"choose a variant":                  {"HELD(wait)", with(move("DECIDED(a)"), choose("V-A")), ""},
		"choose with the variants repeated": {"HELD(wait)", with(move("DECIDED(a)"), choose("V-A", a, b)), ""},
		"choose nothing":                    {"HELD(wait)", move("DECIDED(a)"), "'chosen_variant' must name one of them"},
		"choose what was not offered":       {"HELD(wait)", with(move("DECIDED(c)"), choose("V-C")), "'chosen_variant' must name one of them"},
		"offer and choose at once":          {"HELD(wait)", with(move("DECIDED(c)"), choose("V-C", other)), "reopen it as DETECTED"},
	} {
		path, id := baseConflictGraph(t, c.from, a, b)
		c.move.ConflictID = id
		before := conflictIn(t, path).Lifecycle
		err := Apply(path, today, c.move)
		if (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
		if after := conflictIn(t, path).Lifecycle; err != nil && after != before {
			t.Errorf("%s: refused, yet the graph changed to %s", name, after)
		}
	}
}

// Reopen, change the sides, decide again: each decision stays with what it was about.
func TestReopenedConflictKeepsItsDecisionInTheHistory(t *testing.T) {
	t.Parallel()
	path, id := baseConflictGraph(t, "DECIDED(a)")
	sides := ProposedConflictMemberUpdate{ConflictID: id, RemoveMembers: []string{"R-2"}, AddMembers: []string{"R-3"}}
	if err := Apply(path, today, sides); err == nil || !strings.Contains(err.Error(), "Reopen it") {
		t.Fatalf("the signed sides were changed: %v", err)
	}
	same := ProposedConflictMemberUpdate{ConflictID: id, AddMembers: []string{"R-1"}}
	if err := Apply(path, today, same); err != nil {
		t.Errorf("nothing changes, nothing to refuse: %v", err)
	}
	if err := Apply(path, today, ProposedConflictTransition{ConflictID: id, NewLifecycle: "DETECTED"}); err != nil {
		t.Fatal(err)
	}
	open := conflictIn(t, path)
	if open.Signoff != nil || open.DecidedAt != "" || open.DecidedBy != "" {
		t.Errorf("an open conflict still looks signed: %+v", open)
	}
	if len(open.History) != 1 || open.History[0].Signoff == nil || open.History[0].Signoff.Verbatim != "so be it" ||
		open.History[0].DecidedBy != "outsider" || !strings.Contains(open.History[0].Summary, "DECIDED(a) between R-1, R-2") {
		t.Fatalf("history %+v", open.History)
	}
	third := ontology.Requirement{}
	if r, ok := findReq(reload(t, path), "R-3"); ok {
		third = r
	}
	if third.Owner == "outsider" {
		t.Fatal("the resolver owns a side")
	}
	for _, step := range []Proposal{sides, ProposedConflictTransition{ConflictID: id, NewLifecycle: "ACKNOWLEDGED"},
		ProposedConflictTransition{ConflictID: id, NewLifecycle: "DECIDED(b)", DecidedBy: "outsider", Verbatim: "again"}} {
		if err := Apply(path, today, step); err != nil {
			t.Fatal(err)
		}
	}
	again := conflictIn(t, path)
	if len(again.History) != 1 || again.Signoff == nil || again.Signoff.Verbatim != "again" || again.DecidedAt != today || again.Members[1] != "R-3" {
		t.Errorf("after the new decision: %+v", again)
	}
}

// What the old decision rested on is kept in the history and does not justify the next.
func TestReopenedConflictNeedsAJustificationOfItsOwn(t *testing.T) {
	t.Parallel()
	step := func(path string, p ProposedConflictTransition) error { return Apply(path, today, p) }
	path, id := baseConflictGraph(t, "ACKNOWLEDGED", ontology.Variant{ID: "V-A", Behavior: "allow"}, ontology.Variant{ID: "V-B", Behavior: "forbid"})
	for _, p := range []ProposedConflictTransition{
		{NewLifecycle: "REVISIT_WHEN", RevisitMarker: "launch", DecidedBy: "outsider"},
		{NewLifecycle: "DETECTED"},
		{NewLifecycle: "ACKNOWLEDGED"},
		{NewLifecycle: "DECIDED", DecidedBy: "outsider", Derived: []string{"R-3"}, ChosenVariant: "V-A"},
		{NewLifecycle: "DETECTED"},
		{NewLifecycle: "ACKNOWLEDGED"},
	} {
		p.ConflictID = id
		if err := step(path, p); err != nil {
			t.Fatalf("%s: %v", p.NewLifecycle, err)
		}
	}
	c := conflictIn(t, path)
	if len(c.History) != 2 || !strings.Contains(c.History[0].Summary, "to revisit when launch") ||
		!strings.Contains(c.History[1].Summary, "led to R-3") || !strings.Contains(c.History[1].Summary, "chose V-A: allow") {
		t.Errorf("history %+v", c.History)
	}
	bare := ProposedConflictTransition{ConflictID: id, NewLifecycle: "DECIDED", DecidedBy: "outsider"}
	if err := step(path, bare); err == nil || !strings.Contains(err.Error(), "check_decided_has_rationale_or_derived") {
		t.Errorf("the old derived requirement justified a new decision: %v", err)
	}
	bare.Derived = []string{"R-3"}
	if err := step(path, bare); err != nil {
		t.Errorf("named again, it does: %v", err)
	}
}

// Every signature that another one replaces stays readable.
func TestReplacedSignatureStaysInTheHistory(t *testing.T) {
	t.Parallel()
	a, b := ontology.Variant{ID: "V-A", Behavior: "a"}, ontology.Variant{ID: "V-B", Behavior: "b"}
	path, id := baseConflictGraph(t, "HELD(wait)", a, b)
	if err := Apply(path, today, ProposedConflictTransition{ConflictID: id, NewLifecycle: "DECIDED(a)", DecidedBy: "outsider", Verbatim: "take a", ChosenVariant: "V-A"}); err != nil {
		t.Fatal(err)
	}
	c := conflictIn(t, path)
	if len(c.History) != 1 || c.History[0].Signoff == nil || c.History[0].Signoff.Verbatim != "so be it" || c.History[0].Signoff.Date != "2026-01-02" ||
		!strings.Contains(c.History[0].Summary, "replaced by DECIDED(a); it was HELD(wait)") || c.Signoff.Verbatim != "take a" {
		t.Errorf("history %+v, signoff %+v", c.History, c.Signoff)
	}
}

func TestVariantsHaveIDsOfTheirOwn(t *testing.T) {
	t.Parallel()
	allow, forbid, wait := ontology.Variant{ID: "V-A", Behavior: "allow"}, ontology.Variant{ID: "V-A", Behavior: "forbid"}, ontology.Variant{ID: "V-B", Behavior: "wait"}
	path, id := baseConflictGraph(t, "ACKNOWLEDGED")
	hold := ProposedConflictTransition{ConflictID: id, NewLifecycle: "HELD(wait)", DecidedBy: "outsider", Variants: []ontology.Variant{allow, forbid, wait}}
	if err := Apply(path, today, hold); err == nil || !strings.Contains(err.Error(), "Variant") {
		t.Errorf("two variants under one id: %v", err)
	}
	path, id = baseConflictGraph(t, "HELD(wait)", allow, forbid, wait)
	choose := ProposedConflictTransition{ConflictID: id, NewLifecycle: "DECIDED(a)", DecidedBy: "outsider", ChosenVariant: "V-A"}
	if err := Apply(path, today, choose); err == nil || !strings.Contains(err.Error(), "2 by that id") {
		t.Errorf("an ambiguous choice: %v", err)
	}
}

// A conflict is born detected; the exception is a spec that refuses open ones.
func TestNewConflictStartsDetected(t *testing.T) {
	t.Parallel()
	p := ProposedConflict{Axis: "cost-vs-flexibility", Context: "another", Members: []string{"R-1", "R-3"}, Resolver: "outsider",
		InitialLifecycle: "DECIDED(agreed)", DecidedBy: "outsider"}
	g := baseGraph()
	if err := p.mutate(g, today); err == nil || !strings.Contains(err.Error(), "starts as DETECTED") {
		t.Errorf("an ordinary domain: %v", err)
	}
	g = baseGraph()
	g.SelfHosting = true
	g.Requirements = append(g.Requirements, reqFull("R-constituting-requirements-converge", "sa"))
	if err := p.mutate(g, today); err != nil {
		t.Errorf("the framework's own spec: %v", err)
	}
	p.InitialLifecycle, p.DecidedBy = "", ""
	if err := p.mutate(baseGraph(), today); err != nil {
		t.Errorf("detected: %v", err)
	}
}

// The decision is more than its signature: what it was stays on record when only that
// changed, when nobody signed it, and with the ways out that were not taken.
func TestReplacedDecisionStaysInTheHistory(t *testing.T) {
	t.Parallel()
	a, b := ontology.Variant{ID: "V-A", Behavior: "allow", Costs: "money"}, ontology.Variant{ID: "V-B", Behavior: "forbid", Implies: "a queue"}
	decide := ProposedConflictTransition{NewLifecycle: "DECIDED(allow)", DecidedBy: "outsider"}
	park := ProposedConflictTransition{NewLifecycle: "REVISIT_WHEN", RevisitMarker: "launch", DecidedBy: "outsider"}
	with := func(p ProposedConflictTransition, lifecycle, marker string) ProposedConflictTransition {
		p.NewLifecycle, p.RevisitMarker = lifecycle, marker
		return p
	}
	for name, c := range map[string]struct {
		first, second ProposedConflictTransition
		want          string
	}{
		"another ruling":    {decide, with(decide, "DECIDED(forbid)", ""), "it was DECIDED(allow)"},
		"another condition": {park, with(park, "REVISIT_WHEN", "audit"), "to revisit when launch"},
		"the same again":    {decide, decide, ""},
	} {
		path, id := baseConflictGraph(t, "ACKNOWLEDGED", a, b)
		for _, p := range []ProposedConflictTransition{c.first, c.second} {
			p.ConflictID = id
			if err := Apply(path, today, p); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
		history := conflictIn(t, path).History
		if c.want == "" {
			if len(history) != 0 {
				t.Errorf("%s: %+v", name, history)
			}
			continue
		}
		if len(history) != 1 || !strings.Contains(history[0].Summary, c.want) ||
			!strings.Contains(history[0].Summary, "V-A: allow, costs money") || !strings.Contains(history[0].Summary, "V-B: forbid, implies a queue") {
			t.Errorf("%s: %+v", name, history)
		}
	}
	// Of an old decision only the name and the day are known.
	g := baseGraph()
	c := &g.Conflicts[0]
	c.Lifecycle, c.DecidedBy, c.DecidedAt = "DECIDED(allow)", "outsider", "2025-05-05"
	if err := (ProposedConflictTransition{ConflictID: c.ID, NewLifecycle: "DECIDED(forbid)", DecidedBy: "outsider"}).mutate(g, today); err != nil {
		t.Fatal(err)
	}
	if h := g.Conflicts[0].History; len(h) != 1 || h[0].DecidedBy != "outsider" || !strings.Contains(h[0].Summary, "decided on 2025-05-05") {
		t.Errorf("an unsigned decision: %+v", h)
	}
}

// A new status is not signed by whoever signed the old one, and that word is kept.
func TestAssumptionStatusKeepsItsOwnSignature(t *testing.T) {
	t.Parallel()
	g := baseGraph()
	if len(g.Assumptions) == 0 {
		g.Assumptions = []ontology.Assumption{{ID: "A-1", Statement: "s", Status: "UNCERTAIN", Owner: "outsider"}}
	}
	id := g.Assumptions[0].ID
	move := func(status, by, words string) error {
		return ProposedAssumptionTransition{AssumptionID: id, NewStatus: status, Reason: "because", DecidedBy: by, Verbatim: words}.mutate(g, today)
	}
	if err := move("HOLDS", "nobody-knows", ""); err == nil || !strings.Contains(err.Error(), "not a known Stakeholder") {
		t.Errorf("signed by a stranger: %v", err)
	}
	for _, step := range [][3]string{{"HOLDS", "outsider", "first"}, {"HOLDS", "outsider", "second"}, {"UNCERTAIN", "", ""}} {
		if err := move(step[0], step[1], step[2]); err != nil {
			t.Fatal(err)
		}
	}
	a := g.Assumptions[0]
	if a.Signoff != nil || a.DecidedAt != "" {
		t.Errorf("the new status carries the old signature: %+v", a.Signoff)
	}
	if n := len(a.History); n < 2 || a.History[n-2].Signoff.Verbatim != "first" || a.History[n-1].Signoff.Verbatim != "second" || a.History[n-1].DecidedBy != "outsider" {
		t.Errorf("history %+v", a.History)
	}
}

func TestSignatureOfAComingDayIsRefused(t *testing.T) {
	t.Parallel()
	for date, ok := range map[string]bool{"": true, "2026-01-01": true, "2026-01-02": true, "2026-01-03": false} {
		for _, p := range []Proposal{
			ProposedConflictTransition{Date: date}, ProposedAssumptionTransition{Date: date},
			ProposedGateSignoffBatch{Entries: []GateSignoffEntry{{Date: date}}}, ProposedRequirement{Signoff: &ontology.Signoff{Date: date}},
		} {
			if err := checkDates(p, "2026-01-02"); (err == nil) != ok {
				t.Errorf("%s on %q: %v", p.Kind(), date, err)
			}
		}
	}
	if err := checkDates(ProposedRequirement{ReviewAfter: "2027-01-01"}, "2026-01-02"); err != nil {
		t.Errorf("a planned review: %v", err)
	}
}
