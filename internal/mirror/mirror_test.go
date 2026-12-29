package mirror

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	hotamspec "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

const src = `package p

func Add(a, b int) int { return a + b }

func Other() int { return 1 }
`

func writeSrc(t *testing.T, body string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "p.go"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func hashOf(t *testing.T, root, claim string) string {
	t.Helper()
	h, _, err := Pair(root, claim, []string{"p.go:Add"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestPairChangesWhenImplementationOrClaimChanges(t *testing.T) {
	base := hashOf(t, writeSrc(t, src), "adds")
	if got := hashOf(t, writeSrc(t, strings.Replace(src, "a + b", "a - b", 1)), "adds"); got == base {
		t.Fatal("changing the implementing function must change the pair hash")
	}
	if got := hashOf(t, writeSrc(t, src), "adds two numbers"); got == base {
		t.Fatal("changing the claim must change the pair hash")
	}
}

func TestPairIgnoresUnrelatedCodeAndLineEndings(t *testing.T) {
	base := hashOf(t, writeSrc(t, src), "adds")
	if got := hashOf(t, writeSrc(t, strings.Replace(src, "return 1", "return 2", 1)), "adds"); got != base {
		t.Fatal("editing an unrelated function must not stale the pair")
	}
	if got := hashOf(t, writeSrc(t, strings.ReplaceAll(src, "\n", "\r\n")), "adds"); got != base {
		t.Fatal("CRLF vs LF must not change the pair hash")
	}
}

// A lone \r is not a line break to the Go parser: folding it shifted the
// excerpt off the symbol.
func TestPairLoneCarriageReturnKeepsTheSymbol(t *testing.T) {
	body := strings.Replace(src, "func Add", "// one\rtwo\nfunc Add", 1)
	base := hashOf(t, writeSrc(t, body), "adds")
	if got := hashOf(t, writeSrc(t, strings.Replace(body, "a + b", "a - b", 1)), "adds"); got == base {
		t.Fatal("changing the implementing function must change the pair hash")
	}
}

func TestMarkGoesStaleWhenCodeChanges(t *testing.T) {
	s := hotamspec.NewScenario(t, "R-mirror-mark-goes-stale", "A reading holds only while the rule and its code stay as they were read")
	s.In("ru", "Прочтение действует, только пока правило и его код такие, какими их прочли")
	root := writeSrc(t, src)
	marks := []Mark{{RequirementID: "R-x", PairHash: hashOf(t, root, "adds")}}
	s.Given("a rule whose phrase and code were read together and found to match")
	s.In("ru", "правило, фразу и код которого прочли вместе и признали совпадающими")

	same, _ := StateOf(marks, "R-x", hashOf(t, root, "adds"))
	if same != StateCurrent {
		t.Fatalf("same pair: got %s, want CURRENT", same)
	}
	s.When("nothing has changed")
	s.In("ru", "ничего не изменилось")
	s.Eq("the reading is", same, StateCurrent)
	s.In("ru", "состояние прочтения")

	changed := hashOf(t, writeSrc(t, strings.Replace(src, "a + b", "a * b", 1)), "adds")
	stale, _ := StateOf(marks, "R-x", changed)
	s.When("the code of the rule changes")
	s.In("ru", "код правила меняется")
	s.Eq("the reading is", stale, StateStale)
	s.In("ru", "состояние прочтения")

	none, _ := StateOf(marks, "R-none", changed)
	s.When("a rule nobody has read is asked about")
	s.In("ru", "спрашивают о правиле, которое никто не читал")
	s.Eq("the reading is", none, StateNone)
	s.In("ru", "состояние прочтения")
}

func TestLatestMarkSupersedesEarlierByPosition(t *testing.T) {
	marks := []Mark{{RequirementID: "R-x", PairHash: "old"}, {RequirementID: "R-y"}, {RequirementID: "R-x", PairHash: "new"}}
	if m := Latest(marks, "R-x"); m == nil || m.PairHash != "new" {
		t.Fatalf("latest mark must be the last recorded, got %+v", m)
	}
}

func goodMark() Mark {
	return Mark{RequirementID: "R-x", PairHash: strings.Repeat("a", 64), Verdict: "matches",
		ReviewerKind: "human", Reviewer: "klyde", Date: "2026-12-14", Rationale: "read the pair"}
}

func TestValidateAcceptsGoodMarkAndRejectsEngineAsReviewer(t *testing.T) {
	if p := Validate([]Mark{goodMark()}); len(p) != 0 {
		t.Fatalf("good mark rejected: %v", p)
	}
	for name, mutate := range map[string]func(*Mark){
		"engine reviewer": func(m *Mark) { m.ReviewerKind = "engine" },
		"empty rationale": func(m *Mark) { m.Rationale = "  " },
		"bad verdict":     func(m *Mark) { m.Verdict = "ok" },
		"bad hash":        func(m *Mark) { m.PairHash = "xyz" },
		"bad date":        func(m *Mark) { m.Date = "14.12.2026" },
		"no reviewer":     func(m *Mark) { m.Reviewer = "" },
	} {
		m := goodMark()
		mutate(&m)
		if len(Validate([]Mark{m})) == 0 {
			t.Errorf("%s: malformed mark accepted", name)
		}
	}
}

func TestAppendKeepsHistoryAndRejectsInvalid(t *testing.T) {
	dir := t.TempDir()
	if err := Append(dir, goodMark()); err != nil {
		t.Fatal(err)
	}
	second := goodMark()
	second.Verdict = "partial"
	if err := Append(dir, second); err != nil {
		t.Fatal(err)
	}
	marks, err := Load(dir)
	if err != nil || len(marks) != 2 || marks[0].Verdict != "matches" || marks[1].Verdict != "partial" {
		t.Fatalf("history not preserved: %v %+v", err, marks)
	}
	bad := goodMark()
	bad.ReviewerKind = "engine"
	if err := Append(dir, bad); err == nil {
		t.Fatal("invalid mark must not be appended")
	}
}

// A rename leaves the previous file whole; writing in place would not.
func TestAppendReplacesTheStoreAtomically(t *testing.T) {
	root := t.TempDir()
	mark := Mark{RequirementID: "R-a", PairHash: strings.Repeat("a", 64), Verdict: Verdicts[0],
		ReviewerKind: ReviewerKinds[0], Reviewer: "me", Date: "2026-12-15", Rationale: "read"}
	if err := Append(root, mark); err != nil {
		t.Fatal(err)
	}
	store := filepath.Join(root, filepath.FromSlash(MarksFile))
	previous := filepath.Join(root, "previous.json")
	if err := os.Link(store, previous); err != nil {
		t.Skipf("no hard links: %v", err)
	}
	before, err := os.ReadFile(previous)
	if err != nil {
		t.Fatal(err)
	}
	if err := Append(root, mark); err != nil {
		t.Fatal(err)
	}
	if after, _ := os.ReadFile(previous); string(after) != string(before) {
		t.Fatal("the store was rewritten in place")
	}
}
