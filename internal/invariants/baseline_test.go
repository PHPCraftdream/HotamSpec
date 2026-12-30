package invariants

import (
	"strings"
	"testing"

	hotamspec "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func baselineOf(t *testing.T, vs []Violation) Baseline {
	t.Helper()
	base, err := NewBaseline(vs)
	if err != nil {
		t.Fatal(err)
	}
	return base
}

// Checks that reached no verdict before a write look the same after it. That
// must not read as debt the graph already had.
func TestNoVerdictIsNotOldDebt(t *testing.T) {
	t.Parallel()
	s := hotamspec.NewScenario(t, "R-write-needs-a-verdict", "Checks without a verdict stop a write, an old violation does not")
	s.In("ru", "Проверки без заключения останавливают запись, прежнее нарушение — нет")
	s.Given("checks that reached no verdict on the graph, because the code kept changing or could not be read")
	s.In("ru", "проверки, которые не дали заключения о графе: код продолжал меняться или его не удалось прочитать")
	refused := true
	for _, check := range []string{inputsChangedCheck, inputsUnreadCheck} {
		if base, err := NewBaseline([]Violation{{Check: check, ID: "domain", Message: "same words"}}); err == nil || base != nil {
			refused = false
			t.Errorf("%s: baseline %v, error %v; want only an error", check, base, err)
		}
	}
	s.When("a write asks what the graph showed before it")
	s.In("ru", "запись спрашивает, что граф показывал до неё")
	s.Then("there is nothing to compare with, and the write is refused", refused)
	s.In("ru", "сравнивать не с чем, и запись отклоняется")
	old := Violation{Check: "check_a", ID: "R-x", Message: "an open question"}
	base, err := NewBaseline([]Violation{old})
	s.When("the checks do reach a verdict and find a violation that is there after the write too")
	s.In("ru", "проверки дают заключение и находят нарушение, которое остаётся и после записи")
	s.Then("it is old debt and does not stop the write", err == nil && base.Carries(old))
	s.In("ru", "это старый долг, и запись он не останавливает")
}

func TestBaselineCarries_OnlyTheSameDebt(t *testing.T) {
	t.Parallel()
	v := func(msg string) Violation { return Violation{Check: "check_a", ID: "R-x", Message: msg} }
	base := baselineOf(t, []Violation{
		v(`verified_by entry "a_test.go:TestA" FAILS. Output:
--- FAIL: TestA (0.01s)`),
		v("2 symbols uncovered: alpha; beta"),
	})
	for _, msg := range []string{
		`verified_by entry "a_test.go:TestA" FAILS. Output:
--- FAIL: TestA (1.42s) another run`,
		"1 symbols uncovered: beta", // partly repaired
	} {
		if !base.Carries(v(msg)) {
			t.Errorf("old debt read as new: %q", msg)
		}
	}
	for _, msg := range []string{
		`verified_by entry "b_test.go:TestB" FAILS. Output:`,
		"2 symbols uncovered: alpha; gamma",
		"3 symbols uncovered: alpha; beta; gamma",
	} {
		if base.Carries(v(msg)) {
			t.Errorf("new breakage under an old key read as old debt: %q", msg)
		}
	}
	if Baseline(nil).Carries(v("x")) {
		t.Error("a nil baseline must carry nothing")
	}
}

func TestBaselineCarries_Cases(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		old, new string
		carried  bool
	}{
		"line shifted":            {"model/a.go:42 loops", "model/a.go:47 loops", true},
		"line and column shifted": {"a.go:42:7: loops", "a.go:47:9: loops", true},
		"line in words":           {"A.B (line 42) loops", "A.B (line 47) loops", true},
		"ratio":                   {"covered (3/5) rules", "covered (2/5) rules", true},
		"percent and range":       {"60% of lines 12-15", "40% of lines 14-19", true},
		"keyed counter":           {"verified_by=2 entries", "verified_by=1 entries", true},
		"duration":                {"slow: 1m30.5s", "slow: 250ms", true},
		"temp dir":                {"cannot read /tmp/go-build123456/b001/x", "cannot read /tmp/go-build987654/b001/x", true},
		"hash":                    {"pin " + strings.Repeat("a", 64), "pin " + strings.Repeat("b", 64), true},
		"other conflict id":       {"member of C-d20cf537", "member of C-d20cf538", false},
		"other requirement id":    {"target R-x-2 unknown", "target R-x-3 unknown", false},
		"second breakage":         {"a.go:42 loops", "a.go:42 defers", false},
		"other file":              {"a.go:42 loops", "b.go:42 loops", false},
		"other symbol":            {"a.go:NewRisk missing", "a.go:NewRule missing", false},
	} {
		base := baselineOf(t, []Violation{{Check: "check_a", ID: "x", Message: c.old}})
		if got := base.Carries(Violation{Check: "check_a", ID: "x", Message: c.new}); got != c.carried {
			t.Errorf("%s: carried = %v, want %v", name, got, c.carried)
		}
	}
}
