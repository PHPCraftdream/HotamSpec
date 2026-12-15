package mirror

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

const ledgerSrc = `package p

type Account struct{ Cents int }

// Balance in cents
func (a Account) BalanceCents() int { return a.Cents }

// Fee in cents: one percent of the balance
func (a Account) FeeCents() int { return feeOf(a.Cents) }

// The account is open
func (a Account) Open() bool { return a.Cents >= 0 }

// Interest in cents
func (a Account) InterestCents() int { return a.Cents / 50 }

func feeOf(cents int) int { return cents / 100 }

func plain() int { return 7 }
`

// TestTakeListsWhereReadingIsOwed proves the survey of a domain: an atom with
// no reading is unread, a reading whose pair changed is stale, a current
// reading that found the phrase and the code apart is a question, a current
// matching reading only counts, a plain function nobody read owes nothing, a
// rejected atom owes nothing, and a read requirement whose pair cannot be
// fingerprinted is listed with the reason.
func TestTakeListsWhereReadingIsOwed(t *testing.T) {
	root := writeSrc(t, ledgerSrc)
	req := func(id, ref string) ontology.Requirement {
		return ontology.Requirement{ID: id, Claim: id + " claim", Status: "SETTLED", ImplementedBy: []string{ref}}
	}
	rejected := req("R-rejected", "p.go:Account.InterestCents")
	rejected.Status = "REJECTED"
	g := &ontology.Graph{DomainDir: root, Requirements: []ontology.Requirement{
		req("R-unread", "p.go:Account.BalanceCents"),
		req("R-fee", "p.go:Account.FeeCents"),
		req("R-open", "p.go:Account.Open"),
		req("R-plain-unread", "p.go:plain"),
		req("R-plain-read", "p.go:plain"),
		rejected,
		req("R-broken", "gone.go:Account.Gone"),
	}}
	hash := func(id string) string {
		for _, r := range g.Requirements {
			if r.ID == id {
				h, _, err := Pair(root, r.Claim, r.ImplementedBy, r.VerifiedBy, AtomRefs(g))
				if err != nil {
					t.Fatalf("pair of %s: %v", id, err)
				}
				return h
			}
		}
		t.Fatalf("no requirement %s", id)
		return ""
	}
	mark := func(id, h, verdict string) Mark {
		return Mark{RequirementID: id, PairHash: h, Verdict: verdict, ReviewerKind: "llm", Reviewer: "agent", Date: "2026-12-15", Rationale: "read " + id}
	}
	marks := []Mark{
		mark("R-fee", hash("R-fee"), "matches"),
		mark("R-open", hash("R-open"), "mismatch"),
		mark("R-plain-read", hash("R-plain-read"), "matches"),
		mark("R-rejected", hash("R-rejected"), "matches"),
		mark("R-broken", strings.Repeat("0", 64), "matches"),
	}

	s := Take(g, marks)
	if s.Atoms != 3 || s.Current != 2 {
		t.Errorf("atoms=%d current=%d, want 3 atoms (balance, fee, open) and 2 current readings (fee, plain-read)", s.Atoms, s.Current)
	}
	if !reflect.DeepEqual(s.Unread, []string{"R-unread"}) || len(s.Stale) != 0 {
		t.Errorf("unread=%v stale=%v, want only R-unread unread", s.Unread, s.Stale)
	}
	if len(s.Questions) != 1 || s.Questions[0].RequirementID != "R-open" || s.Questions[0].Verdict != "mismatch" || s.Questions[0].Note != "read R-open" {
		t.Errorf("questions=%+v, want R-open with its mismatch and rationale", s.Questions)
	}
	if len(s.Unreadable) != 1 || s.Unreadable[0].RequirementID != "R-broken" || s.Unreadable[0].Note == "" {
		t.Errorf("unreadable=%+v, want R-broken with a reason", s.Unreadable)
	}
	if !s.Owed() {
		t.Error("a survey with unread atoms owes reading")
	}

	// Editing the helper that only the fee atom reaches makes that reading
	// stale and leaves the others where they were.
	edited := strings.Replace(ledgerSrc, "return cents / 100", "return cents / 99", 1)
	if err := os.WriteFile(filepath.Join(root, "p.go"), []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	s = Take(g, marks)
	if !reflect.DeepEqual(s.Stale, []string{"R-fee"}) || s.Current != 1 || len(s.Questions) != 1 {
		t.Errorf("after the helper edit: stale=%v current=%d questions=%d, want R-fee stale, plain-read current, R-open still a question", s.Stale, s.Current, len(s.Questions))
	}

	// Nothing is owed once every atom has a current matching reading.
	g.Requirements = g.Requirements[:2]
	marks = []Mark{mark("R-unread", hash("R-unread"), "matches"), mark("R-fee", hash("R-fee"), "matches")}
	if s = Take(g, marks); s.Owed() || s.Current != 2 {
		t.Errorf("all read: %+v, want nothing owed", s)
	}
}

// TestTakeShowsAcceptance proves the acceptance half of the survey: a domain
// where nobody has accepted anything is asked for no acceptance; once one rule
// is accepted, the other atoms read as not accepted; an acceptance given for
// another pair, or with no pair fingerprint, reads as changed since; a
// declined (DEFERRED) latest entry is not an acceptance; and editing the code
// an accepted atom reaches turns its acceptance into changed since.
func TestTakeShowsAcceptance(t *testing.T) {
	root := writeSrc(t, ledgerSrc)
	req := func(id, ref string) ontology.Requirement {
		return ontology.Requirement{ID: id, Claim: id + " claim", Status: "SETTLED", ImplementedBy: []string{ref}}
	}
	g := &ontology.Graph{DomainDir: root, Requirements: []ontology.Requirement{
		req("R-balance", "p.go:Account.BalanceCents"),
		req("R-fee", "p.go:Account.FeeCents"),
		req("R-open", "p.go:Account.Open"),
		req("R-interest", "p.go:Account.InterestCents"),
	}}
	s := Take(g, nil)
	if s.Accepting || len(s.Unaccepted) != 0 || s.AcceptanceOwed() {
		t.Fatalf("no acceptance recorded: %+v, want acceptance not asked of the domain", s)
	}

	hash := func(i int) string {
		h, _, err := Pair(root, g.Requirements[i].Claim, g.Requirements[i].ImplementedBy, nil, AtomRefs(g))
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	accept := func(state string, evidence ...string) ontology.GateSignoff {
		return ontology.GateSignoff{Stage: ontology.GateStageAcceptance, State: state, Evidence: evidence,
			PipelineRun: "acceptance-2026-12-15", DeferredReason: "asked for a change",
			Signoff: &ontology.Signoff{DecidedBy: "analyst", Verbatim: "yes", Instrument: "personal"}}
	}
	g.Requirements[1].GateSignoffs = []ontology.GateSignoff{accept("SIGNED", PairEvidencePrefix+hash(1))}
	g.Requirements[2].GateSignoffs = []ontology.GateSignoff{accept("SIGNED", PairEvidencePrefix+strings.Repeat("0", 64))}
	g.Requirements[3].GateSignoffs = []ontology.GateSignoff{
		accept("SIGNED", PairEvidencePrefix+hash(3)),
		accept("DEFERRED"),
	}
	s = Take(g, nil)
	if !s.Accepting || s.Accepted != 1 {
		t.Errorf("accepting=%v accepted=%d, want accepting with R-fee accepted", s.Accepting, s.Accepted)
	}
	if !reflect.DeepEqual(s.Unaccepted, []string{"R-balance", "R-interest"}) {
		t.Errorf("unaccepted=%v, want R-balance (never) and R-interest (declined last)", s.Unaccepted)
	}
	if !reflect.DeepEqual(s.AcceptedChanged, []string{"R-open"}) || !s.AcceptanceOwed() {
		t.Errorf("accepted_changed=%v, want R-open (accepted for another pair)", s.AcceptedChanged)
	}

	// Editing the helper only the fee atom reaches: its acceptance is now of
	// another pair.
	edited := strings.Replace(ledgerSrc, "return cents / 100", "return cents / 99", 1)
	if err := os.WriteFile(filepath.Join(root, "p.go"), []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	if s = Take(g, nil); s.Accepted != 0 || !reflect.DeepEqual(s.AcceptedChanged, []string{"R-fee", "R-open"}) {
		t.Errorf("after the helper edit: accepted=%d changed=%v, want R-fee and R-open changed since", s.Accepted, s.AcceptedChanged)
	}
}
