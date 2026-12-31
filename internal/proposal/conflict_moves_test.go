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
