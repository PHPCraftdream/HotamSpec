package invariants

import (
	"strings"
	"testing"
)

func TestBaselineCarries_OnlyTheSameDebt(t *testing.T) {
	t.Parallel()
	v := func(msg string) Violation { return Violation{Check: "check_a", ID: "R-x", Message: msg} }
	base := NewBaseline([]Violation{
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
		base := NewBaseline([]Violation{{Check: "check_a", ID: "x", Message: c.old}})
		if got := base.Carries(Violation{Check: "check_a", ID: "x", Message: c.new}); got != c.carried {
			t.Errorf("%s: carried = %v, want %v", name, got, c.carried)
		}
	}
}
