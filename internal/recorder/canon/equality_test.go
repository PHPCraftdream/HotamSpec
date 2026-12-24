package hotamspec

import (
	"errors"
	"fmt"
	"math"
	"testing"
	"time"
)

type eqPair struct{ a, b string }

type eqNode struct {
	n    int
	next *eqNode
}

type eqBox[V any] struct{ v V }

func (b eqBox[V]) Value() V { return b.v }

type eqRef[V any] struct{ v V }

func (b *eqRef[V]) Value() V { return b.v }

type eqFail struct{ err error }

func (f eqFail) Err() error { return f.err }

func TestEq_ComparesValuesNotPrintedText(t *testing.T) {
	ring := func() *eqNode { n := &eqNode{n: 1}; n.next = n; return n }
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cases := []struct {
		name      string
		got, want any
		ok        bool
	}{
		{"one empty string vs empty slice", []string{""}, []string{}, false},
		{"split strings", []string{"a b"}, []string{"a", "b"}, false},
		{"unexported fields printing alike", eqPair{"a b", "c"}, eqPair{"a", "b c"}, false},
		{"map value printing alike", map[string][]string{"k": {""}}, map[string][]string{"k": {}}, false},
		{"error types with one text in a field", []error{errors.New("code 1")}, []error{&displayError{1}}, false},
		{"int vs string in any", []any{1}, []any{"1"}, false},
		{"nil and empty slice", []string(nil), []string{}, true},
		{"nil and empty map", map[string]int(nil), map[string]int{}, true},
		{"equal maps", map[string]int{"a": 1, "b": 2}, map[string]int{"b": 2, "a": 1}, true},
		{"NaN", math.NaN(), math.NaN(), true},
		{"negative zero", math.Copysign(0, -1), 0.0, false},
		{"time", now, now, true},
		{"other time", now, now.Add(time.Second), false},
		{"cycle", ring(), ring(), true},
		{"same error text", errors.New("x"), errors.New("x"), true},
		{"equal wrapped errors", fmt.Errorf("w: %w", errDisplayClosed), fmt.Errorf("w: %w", errDisplayClosed), true},
	}
	for _, c := range cases {
		s := NewScenario(&fakeT{}, "R-eq", "equality")
		if got := s.Eq("v", c.got, c.want); got != c.ok {
			t.Errorf("%s: Eq(%#v, %#v) = %v, want %v", c.name, c.got, c.want, got, c.ok)
		}
		if got := Observe("v", nil, c.got, c.want).Passed; got != c.ok {
			t.Errorf("%s: Observe passed = %v, want %v", c.name, got, c.ok)
		}
	}
}

// A rule case is audited on exact typed values, so the test must agree.
func TestFact_RuleCaseRefusesWrappedError(t *testing.T) {
	ft := &fakeRecordT{name: "TestCase"}
	wrapped := fmt.Errorf("withdraw: %w", errDisplayClosed)
	evidence := Fact(ft, eqFail{wrapped}.Err, errDisplayClosed, WithCase(CaseContext{ID: "c"}))
	if evidence.Passed || len(ft.errors) != 1 {
		t.Errorf("a wrapped error passed a rule case: passed=%v errors=%v", evidence.Passed, ft.errors)
	}
	for _, o := range evidence.Observations {
		if o.Passed {
			t.Errorf("observation passed: %+v", o)
		}
	}
	ft = &fakeRecordT{name: "TestCase"}
	if evidence := Fact(ft, eqFail{errDisplayClosed}.Err, errDisplayClosed, WithCase(CaseContext{ID: "c"})); !evidence.Passed || len(ft.errors) != 0 {
		t.Errorf("the sentinel itself failed: %v", ft.errors)
	}
}

func TestFact_GenericReceiver(t *testing.T) {
	ft := &fakeT{}
	if evidence := Fact(ft, eqBox[int]{1}.Value, 1); !evidence.Passed || evidence.Subject == "" {
		t.Errorf("value receiver: %+v fatal=%q", evidence, ft.fatal)
	}
	ft = &fakeT{}
	if evidence := Fact(ft, (&eqRef[string]{"a"}).Value, "a"); !evidence.Passed || evidence.Subject == "" {
		t.Errorf("pointer receiver: %+v fatal=%q", evidence, ft.fatal)
	}
}
