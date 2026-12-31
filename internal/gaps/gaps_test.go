package gaps

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	hotamspec "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
	recordervendor "github.com/PHPCraftdream/HotamSpec/internal/recorder/vendor"
)

const demoModel = `package model

import "errors"

// MaxLoans is the loan limit.
const MaxLoans = 3

// State is where an account is.
type State string

const (
	Open   State = "open"
	Held   State = "held"
	Closed State = "closed"
)

// ErrClosed is returned for a closed account.
var ErrClosed = errors.New("closed")

// ErrAbsurd is returned for an impossible number of loans.
var ErrAbsurd = errors.New("absurd")

// Member is one account.
type Member struct {
	Loans int
	State State
}

// A member may borrow while under the loan limit
// not: A member at the loan limit may not borrow
func (m Member) MayBorrow() bool { return m.Loans < MaxLoans }

// An account is active unless it is closed
// not: A closed account is not active
func (m Member) Active() bool { return m.State != Closed }

// Borrowing fails for a closed account
func (m Member) BorrowError() error { return check(m) }

func check(m Member) error {
	if m.State == Closed {
		return ErrClosed
	}
	if m.Loans > 100 {
		return ErrAbsurd
	}
	return nil
}

// A member never holds a negative number of loans
//
//hotam:invariant
func (m Member) LoansNonNegative() bool { return m.Loans >= 0 }
`

const demoTest = `package model

import (
	"testing"

	"gapsdemo-spec/hotamspec"
)

func TestMayBorrow(t *testing.T) {
	hotamspec.Fact(t, Member{Loans: 0}.MayBorrow, true)
	hotamspec.Fact(t, Member{Loans: 5}.MayBorrow, false)
}

func TestActive(t *testing.T) {
	hotamspec.Holds(t, Member{State: Open}.Active)
}

func TestBorrowError(t *testing.T) {
	hotamspec.Fact(t, Member{State: Closed}.BorrowError, ErrClosed, hotamspec.WithCase(hotamspec.CaseContext{ID: "closed"}))
}

func TestLoansNonNegative(t *testing.T) {
	hotamspec.Holds(t, Member{Loans: 2}.LoansNonNegative)
}
`

// nestedRun reports a run under the engine's recursion guard: when the engine
// re-executes these tests as verified_by targets, the go test runs Collect
// starts are refused at that nesting level, so the cards carry a problem and
// the thesis is proven only by the outer, unguarded run.
func nestedRun() bool { return os.Getenv("HOTAM_VERIFIED_BY_EXEC_GUARD") != "" }

func writeDemoDomain(t *testing.T, model, test string) *ontology.Graph {
	t.Helper()
	domain := t.TempDir()
	files := map[string]string{
		"spec/go.mod":                 "module gapsdemo-spec\n\ngo 1.25\n",
		"spec/hotamspec/hotamspec.go": recordervendor.Source(),
		"spec/model/model.go":         model,
		"spec/model/model_test.go":    test,
	}
	for rel, text := range files {
		path := filepath.Join(domain, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	req := func(id, symbol, test string) ontology.Requirement {
		return ontology.Requirement{ID: id, Status: "SETTLED", Claim: id,
			ImplementedBy: []string{"spec/model/model.go:" + symbol},
			VerifiedBy:    []string{"spec/model/model_test.go:" + test}}
	}
	return &ontology.Graph{DomainDir: domain, SelfExecutingAtoms: true, Requirements: []ontology.Requirement{
		req("R-member-may-borrow", "Member.MayBorrow", "TestMayBorrow"),
		req("R-member-active", "Member.Active", "TestActive"),
		req("R-member-borrow-error", "Member.BorrowError", "TestBorrowError"),
		req("R-member-loans-non-negative", "Member.LoansNonNegative", "TestLoansNonNegative"),
		{ID: "R-prose-only", Status: "SETTLED", Claim: "prose"},
	}}
}

func hintsByCard(t *testing.T, rep Report) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for _, c := range rep.Cards {
		if c.Problem != "" {
			t.Fatalf("%s: %s", c.ID, c.Problem)
		}
		if len(c.Examples) == 0 {
			t.Fatalf("%s recorded no example", c.ID)
		}
		out[c.ID] = []string{}
		for _, h := range c.Hints {
			out[c.ID] = append(out[c.ID], h.Code+" "+h.Ref+" "+h.Text)
		}
		sort.Strings(out[c.ID])
	}
	return out
}

func requireHint(t *testing.T, hints []string, parts ...string) {
	t.Helper()
	for _, h := range hints {
		ok := true
		for _, p := range parts {
			ok = ok && strings.Contains(h, p)
		}
		if ok {
			return
		}
	}
	t.Errorf("no hint with %q among:\n%s", parts, strings.Join(hints, "\n"))
}

func TestCollect_HintsWhatTheExamplesLeaveOut(t *testing.T) {
	g := writeDemoDomain(t, demoModel, demoTest)
	rep, err := Collect(g, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if nestedRun() {
		return
	}
	got := hintsByCard(t, rep)
	if len(got) != 4 {
		t.Fatalf("want a card per atom (4), got %d: %v", len(got), got)
	}

	for _, id := range []string{"R-member-may-borrow", "R-member-active"} {
		requireHint(t, got[id], "example-as-law", "//hotam:invariant")
	}

	borrow := got["R-member-may-borrow"]
	requireHint(t, borrow, CodeBoundary, "m.Loans < MaxLoans", "the examples give Loans 0, 5", "none at 2, 3")
	if len(borrow) != 2 {
		t.Errorf("may-borrow shows both answers and needs only the boundary and its condition: %v", borrow)
	}

	active := got["R-member-active"]
	requireHint(t, active, CodeOneAnswer, "every example answers true", "`not:` phrase is never shown")
	requireHint(t, active, CodeEnumUnseen, "reads State (Closed)", "no example uses Held, Closed")

	failing := got["R-member-borrow-error"]
	requireHint(t, failing, CodeOneAnswer, "every example fails")
	requireHint(t, failing, CodeUncovered, "spec/model/model.go:45", "helper check", "return ErrAbsurd")
	requireHint(t, failing, CodeUncovered, "spec/model/model.go:47", "return nil")
	requireHint(t, failing, CodeEnumUnseen, "no example uses Open, Held")
	requireHint(t, failing, CodeNoInput, "1 of 1 cases")

	if law := got["R-member-loans-non-negative"]; len(law) != 0 {
		t.Errorf("a law marked %s asks for no false case and no boundary: %v", InvariantDirective, law)
	}
}

func TestCollect_FullExamplesLeaveNoHint(t *testing.T) {
	full := `package model

import (
	"testing"

	"gapsdemo-spec/hotamspec"
)

func c(id string) hotamspec.Evidence {
	return hotamspec.WithCase(hotamspec.CaseContext{ID: id})
}

// Objects kept in package variables are examples like any other.
var (
	atLimit = Member{Loans: 3}
	closed  = Member{State: Closed}
)

func TestMayBorrow(t *testing.T) {
	hotamspec.Fact(t, Member{Loans: 2}.MayBorrow, true, c("under"), hotamspec.WithInput(2))
	hotamspec.Fact(t, atLimit.MayBorrow, false, c("at-limit"), hotamspec.WithInput(3))
}

// A narrated Given states the condition just as cases do.
func TestActive(t *testing.T) {
	hotamspec.NewScenario(t, "R-member-active", "accounts").Given("an account in each state")
	for _, s := range []State{Open, Held} {
		hotamspec.Holds(t, Member{State: s}.Active)
	}
	hotamspec.Holds(t, closed.Active, hotamspec.Expect(false))
}

func TestBorrowError(t *testing.T) {
	in := func(m Member) hotamspec.EvidenceOption { return hotamspec.WithInput(string(m.State)) }
	for _, tc := range []struct {
		id   string
		m    Member
		want error
	}{
		{"closed", Member{State: Closed}, ErrClosed},
		{"open", Member{State: Open}, nil},
		{"held", Member{State: Held}, nil},
	} {
		hotamspec.Fact(t, tc.m.BorrowError, tc.want, hotamspec.WithCase(hotamspec.CaseContext{ID: tc.id}), in(tc.m))
	}
	hotamspec.Fact(t, Member{Loans: 101}.BorrowError, ErrAbsurd, hotamspec.WithCase(hotamspec.CaseContext{ID: "absurd"}), hotamspec.WithInput(101))
}

func TestLoansNonNegative(t *testing.T) {
	hotamspec.Holds(t, Member{Loans: 2}.LoansNonNegative)
}
`
	g := writeDemoDomain(t, demoModel, full)
	rep, err := Collect(g, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if nestedRun() {
		return
	}
	for id, hints := range hintsByCard(t, rep) {
		if len(hints) != 0 {
			t.Errorf("%s: examples that show every case leave no hint, got:\n%s", id, strings.Join(hints, "\n"))
		}
	}
}

func TestCollect_SelectsByIDAndByChange(t *testing.T) {
	g := writeDemoDomain(t, demoModel, demoTest)
	rep, err := Collect(g, Options{IDs: []string{"R-member-active", "R-prose-only", "R-nope"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Cards) != 1 || rep.Cards[0].ID != "R-member-active" {
		t.Fatalf("want only the named atom's card, got %+v", rep.Cards)
	}
	notes := map[string]string{}
	for _, n := range rep.Notes {
		notes[n.ID] = n.Text
	}
	if !strings.Contains(notes["R-prose-only"], "no atom-shaped method") || !strings.Contains(notes["R-nope"], "no such requirement") {
		t.Errorf("named ids without a card must say why: %v", rep.Notes)
	}

	helperFile := filepath.Join(g.DomainDir, "spec", "model", "model.go")
	rep, err = Collect(g, Options{Changed: func(abs string) bool { return abs == helperFile }})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Cards) != 4 {
		t.Errorf("a change to the model file selects every atom in it, got %d cards", len(rep.Cards))
	}
	rep, err = Collect(g, Options{Changed: func(string) bool { return false }})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Cards) != 0 {
		t.Errorf("nothing changed selects nothing, got %d cards", len(rep.Cards))
	}
}

func TestCollect_NonAtomDomainIsANote(t *testing.T) {
	rep, err := Collect(&ontology.Graph{}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Cards) != 0 || len(rep.Notes) != 1 || !strings.Contains(rep.Notes[0].Text, "self_executing_atoms") {
		t.Errorf("a domain without atoms gets one note and no card: %+v", rep)
	}
}

func TestInvariantMarker(t *testing.T) {
	for _, tc := range []struct {
		doc                string
		marked, misspelled bool
	}{
		{"// A law\n//\n//hotam:invariant\n", true, false},
		{"// A law\n// hotam:invariant\n", false, true},
		{"// A law\n//hotam:invariant because\n", false, true},
		{"// Plain phrase\n", false, false},
	} {
		src := "package p\n\ntype T struct{}\n\n" + tc.doc + "func (T) Law() bool { return true }\n"
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		marked, misspelled := invariantMarkerOfFile(t, dir)
		if marked != tc.marked || misspelled != tc.misspelled {
			t.Errorf("%q: marked=%v misspelled=%v, want %v %v", tc.doc, marked, misspelled, tc.marked, tc.misspelled)
		}
	}
}

func invariantMarkerOfFile(t *testing.T, dir string) (bool, bool) {
	t.Helper()
	pkg, err := gate.LoadPackageFuncs(dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	pf := pkg.Lookup("T.Law")
	if pf == nil {
		t.Fatal("T.Law not found")
	}
	return invariantMarker(pf.Decl)
}

func TestBuildModelMap(t *testing.T) {
	model := demoModel + `
// Archived accounts are kept for the record.
const Archived State = "archived"

// Ledger holds the members of a branch.
type Ledger struct {
	Members []Member
	Notes   string
}

// Number of members over the loan limit
func (l Ledger) OverLimit() int {
	n := 0
	for _, m := range l.Members {
		if m.Loans >= MaxLoans {
			n++
		}
	}
	return n
}

// WithLoans is the member holding n loans.
func (m Member) WithLoans(n int) Member { m.Loans = n; return m }

// Closing is refused while loans are out.
func (m Member) Close() (Member, error) {
	if m.Loans > 0 {
		return m, ErrClosed
	}
	m.State = Closed
	return m, nil
}
`
	g := writeDemoDomain(t, model, demoTest)
	g.Requirements = append(g.Requirements, ontology.Requirement{ID: "R-ledger-over-limit", Status: "SETTLED", Claim: "over",
		ImplementedBy: []string{"spec/model/model.go:Ledger.OverLimit"}, VerifiedBy: []string{"spec/model/model_test.go:TestMayBorrow"}})
	mm, err := BuildModelMap(g)
	if err != nil {
		t.Fatal(err)
	}
	types := map[string]ModelType{}
	for _, mt := range mm.Types {
		types[mt.Name] = mt
	}
	if len(types) != 2 || len(types["Member"].Atoms) != 4 || len(types["Ledger"].Atoms) != 1 {
		t.Fatalf("want Member (4 atoms) and Ledger (1 atom), got %+v", mm.Types)
	}
	loans := types["Member"].Fields[0]
	if loans.Name != "Loans" || strings.Join(loans.ReadBy, ",") != "R-member-may-borrow,R-member-borrow-error,R-member-loans-non-negative,R-ledger-over-limit" {
		t.Errorf("Loans is read by every atom that compares it, through helpers and ranges too: %+v", loans)
	}
	if state := types["Member"].Fields[1]; !state.IsState {
		t.Errorf("a field of an enumerated type is a state: %+v", state)
	}
	var got []string
	for _, h := range mm.Hints {
		got = append(got, h.Code+" "+h.Ref+" "+h.Text)
	}
	requireHint(t, got, CodeFieldUnread, "Ledger.Notes is read by no atom")
	requireHint(t, got, CodeStateUnreached, "State value(s) Held, Archived")
	requireHint(t, got, CodeOperationUnguarded, "Member.WithLoans changes the Member with no case where it is refused")
	if len(got) != 3 {
		t.Errorf("Close has its refusal and Closed is set by it; want exactly 3 hints:\n%s", strings.Join(got, "\n"))
	}
}

// The static map runs no test, so this story holds in a nested run as well.
func TestModelMap_AsksForTheStateNoExampleShows(t *testing.T) {
	s := hotamspec.NewScenario(t, "R-gaps-hints-what-examples-leave-out", "A state no example shows is asked about until one shows it")
	s.In("ru", "О состоянии, которого нет в примерах, спрашивают, пока его не покажут")
	asked := func(test string) bool {
		mm, err := BuildModelMap(writeDemoDomain(t, demoModel, test))
		if err != nil {
			t.Fatal(err)
		}
		return slices.ContainsFunc(mm.Hints, func(h Hint) bool { return h.Code == CodeStateUnreached && strings.Contains(h.Text, "Held") })
	}
	s.Given("a member who can be open, held or closed, and examples that never show a held one")
	s.In("ru", "читатель, который бывает открыт, приостановлен или закрыт, и примеры, где приостановленного нет")
	s.When("the gaps of the model are listed")
	s.In("ru", "перечисляют пробелы модели")
	s.Then("the held state is named", asked(demoTest))
	s.In("ru", "названо состояние «приостановлен»")
	s.When("an example with a held member is added")
	s.In("ru", "добавляют пример с приостановленным читателем")
	s.Then("the held state is no longer named", !asked(demoTest+"\nvar onHold = Member{State: Held}\n"))
	s.In("ru", "состояние «приостановлен» больше не названо")
}

// The requirement has an id of its own and one example is linked only by its case.
func TestCollect_FindsExamplesByMethodAndCase(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the demo domain's tests; skipped in -short")
	}
	const examples = `package model

import (
	"testing"

	"gapsdemo-spec/hotamspec"
)

func TestActive(t *testing.T) { hotamspec.Holds(t, Member{State: Open}.Active) }

func TestClosed(t *testing.T) {
	t.Run("closed", func(t *testing.T) { hotamspec.Holds(t, Member{State: Closed}.Active, hotamspec.Expect(false)) })
}
`
	g := writeDemoDomain(t, demoModel, examples)
	g.Requirements = []ontology.Requirement{{ID: "R-account-in-use", Status: "SETTLED", Claim: "x", AtomDiscovered: true,
		ImplementedBy: []string{"spec/model/model.go:Member.Active"}, VerifiedBy: []string{"spec/model/model_test.go:TestActive"},
		Cases: []ontology.CaseDefinition{{ID: "closed", Test: "spec/model/model_test.go:TestClosed/closed"}}}}
	rep, err := Collect(g, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Cards) != 1 || len(rep.Cards[0].Examples) != 2 {
		t.Fatalf("both examples must be found: %+v", rep.Cards)
	}
	for _, hint := range rep.Cards[0].Hints {
		if hint.Code == CodeNoExamples || hint.Code == CodeOneAnswer {
			t.Errorf("both answers are shown: %+v", hint)
		}
	}
}

// An assigned subtest has the examples and the coverage of its own run; a shared case
// is a test of every atom it names.
func TestCollect_AssignedSubtestStandsAlone(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the demo domain's tests; skipped in -short")
	}
	const examples = `package model

import (
	"testing"

	"gapsdemo-spec/hotamspec"
)

func TestAll(t *testing.T) {
	t.Run("x", func(t *testing.T) { hotamspec.Holds(t, Member{State: Open}.Active) })
	t.Run("y", func(t *testing.T) { hotamspec.Fact(t, Member{State: Closed}.BorrowError, ErrClosed) })
	t.Run("xy", func(t *testing.T) { hotamspec.Fact(t, Member{Loans: 101}.BorrowError, ErrAbsurd) })
}
`
	const test = "spec/model/model_test.go:TestAll/"
	atom := func(id, symbol, verified string, cases ...ontology.CaseDefinition) ontology.Requirement {
		return ontology.Requirement{ID: id, Status: "SETTLED", Claim: id, ImplementedBy: []string{"spec/model/model.go:" + symbol}, VerifiedBy: []string{verified}, Cases: cases}
	}
	g := writeDemoDomain(t, demoModel, examples)
	g.Requirements = []ontology.Requirement{atom("R-error", "Member.BorrowError", test+"x")}
	rep, err := Collect(g, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if card := rep.Cards[0]; len(card.Examples) != 0 || !slices.ContainsFunc(card.Hints, func(h Hint) bool { return h.Code == CodeNoExamples }) {
		t.Errorf("a sibling lent its example: %+v", card)
	}
	g.Requirements = []ontology.Requirement{atom("R-error", "Member.BorrowError", test+"y")}
	if rep, err = Collect(g, Options{}); err != nil {
		t.Fatal(err)
	}
	if card := rep.Cards[0]; len(card.Examples) != 1 || !slices.ContainsFunc(card.Hints, func(h Hint) bool {
		return h.Code == CodeUncovered && strings.Contains(h.Text, "return ErrAbsurd")
	}) {
		t.Errorf("a sibling lent its coverage: %+v", card)
	}
	shared := atom("R-active", "Member.Active", test+"x", ontology.CaseDefinition{ID: "K", Test: test + "y", AtomIDs: []string{"R-active", "R-error"}})
	other := atom("R-error", "Member.BorrowError", "")
	other.VerifiedBy = nil
	g.Requirements = []ontology.Requirement{shared, other}
	if rep, err = Collect(g, Options{IDs: []string{"R-error"}}); err != nil {
		t.Fatal(err)
	}
	if card := rep.Cards[0]; len(card.Examples) != 1 || len(card.Tests) != 1 || card.Tests[0] != test+"y" {
		t.Errorf("the shared case is not the atom's: %+v", card)
	}
}
