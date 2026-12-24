package invariants

import "testing"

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
