package hotamspec

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

type displayTransfer struct {
	From   int
	To     int
	Amount float64
}

type displayLine struct {
	SKU   string
	Units int
	Note  *string
}

type displayHidden struct {
	Name   string
	secret int
}

type displayNamed struct{ Cents int }

func (n displayNamed) String() string { return fmt.Sprintf("%d.%02d EUR", n.Cents/100, n.Cents%100) }

type displayProbe struct {
	err    error
	ratio  float64
	count  int
	inputs []displayLine
}

func (p displayProbe) Err() error           { return p.err }
func (p displayProbe) Ratio() float64       { return p.ratio }
func (p displayProbe) Count() int           { return p.count }
func (p displayProbe) Positive() bool       { return p.ratio > 0 }
func (p displayProbe) Lines() []displayLine { return p.inputs }

func TestRenderValue_StructByField(t *testing.T) {
	note := "gift"
	cases := []struct {
		name  string
		value any
		want  string
	}{
		{"exported fields in declaration order", displayTransfer{From: 1, To: 2, Amount: 10.5}, "{From:1 To:2 Amount:10.5}"},
		{"pointer field followed, nil shown", []displayLine{{SKU: "pen", Units: 2, Note: &note}, {SKU: "ink", Units: 1}}, "[{SKU:pen Units:2 Note:gift} {SKU:ink Units:1 Note:<nil>}]"},
		{"slice of pointers to structs", []*displayTransfer{{From: 3, To: 4}}, "[{From:3 To:4 Amount:0}]"},
		{"unexported field keeps fmt text", displayHidden{Name: "a", secret: 7}, "{a 7}"},
		{"own String method wins", displayNamed{Cents: 1050}, "10.50 EUR"},
		{"plain slices unchanged", []int{1, 2, 3}, "[1 2 3]"},
		{"empty struct unchanged", struct{}{}, "{}"},
	}
	for _, tc := range cases {
		if got := renderValue(tc.value); got != tc.want {
			t.Errorf("%s: renderValue = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestTypedValue_StructIsAnObject(t *testing.T) {
	typed := typedValue(displayTransfer{From: 1, To: 2, Amount: 10.5})
	if typed.Kind != "object" || len(typed.Fields) != 3 {
		t.Fatalf("struct typed value = %+v, want an object of three fields", typed)
	}
	if from := typed.Fields["From"]; from.Kind != "integer" || from.Integer != "1" {
		t.Errorf("From = %+v, want integer 1", from)
	}
	if amount := typed.Fields["Amount"]; amount.Kind != "float" {
		t.Errorf("Amount = %+v, want a float", amount)
	}
	items := typedValue([]displayLine{{SKU: "pen", Units: 2}})
	if items.Kind != "array" || len(items.Items) != 1 || items.Items[0].Kind != "object" || items.Items[0].Fields["Note"].Kind != "null" {
		t.Errorf("slice of structs typed value = %+v, want an array of objects with a null Note", items)
	}
	for name, value := range map[string]any{"unexported": displayHidden{Name: "a"}, "stringer": displayNamed{Cents: 5}} {
		if typed := typedValue(value); typed.Kind != "text" {
			t.Errorf("%s: typed kind = %q, want text", name, typed.Kind)
		}
	}
}

func TestWithInput_StructShowsWhatWentIn(t *testing.T) {
	ft := &fakeT{}
	evidence := Fact(ft, displayProbe{count: 2}.Count, 2, WithInput(displayTransfer{From: 1, To: 2}))
	if len(ft.errors) != 0 || ft.fatal_ {
		t.Fatalf("Fact failed: %v %s", ft.errors, ft.fatal)
	}
	if evidence.Input != "{From:1 To:2 Amount:0}" {
		t.Errorf("Input = %q, want the struct by field", evidence.Input)
	}
	own := evidence.Observations[len(evidence.Observations)-1]
	if own.RawInput == nil || own.RawInput.Kind != "object" || own.RawInput.Fields["To"].Integer != "2" {
		t.Errorf("RawInput = %+v, want an object with To=2", own.RawInput)
	}
}

func TestStructEqualityStaysFieldStrict(t *testing.T) {
	s := NewScenario(&fakeT{}, "R-struct-eq", "struct equality")
	if !s.Eq("same", displayTransfer{From: 1, To: 2}, displayTransfer{From: 1, To: 2}) {
		t.Error("equal structs compared unequal")
	}
	ft := &fakeT{}
	s = NewScenario(ft, "R-struct-eq", "struct equality")
	if s.Eq("differ", displayTransfer{From: 1, To: 2}, displayTransfer{From: 1, To: 3}) || len(ft.errors) != 1 {
		t.Errorf("structs differing in one field compared equal: %v", ft.errors)
	}
	ft = &fakeT{}
	s = NewScenario(ft, "R-struct-eq", "struct equality")
	if s.Eq("hidden", displayHidden{Name: "a", secret: 1}, displayHidden{Name: "a", secret: 2}) {
		t.Error("structs differing in an unexported field compared equal")
	}
}

var errDisplayClosed = errors.New("account closed")

func TestFact_ErrorMatchesWrappedSentinel(t *testing.T) {
	ft := &fakeT{}
	wrapped := fmt.Errorf("withdraw 10: %w", errDisplayClosed)
	evidence := Fact(ft, displayProbe{err: wrapped}.Err, errDisplayClosed)
	if !evidence.Passed || len(ft.errors) != 0 {
		t.Fatalf("wrapped sentinel did not match: %v", ft.errors)
	}
	if evidence.Value != "withdraw 10: account closed" {
		t.Errorf("Value = %q, want the real error text", evidence.Value)
	}
	ft = &fakeT{}
	if evidence := Fact(ft, displayProbe{err: errors.New("account frozen")}.Err, errDisplayClosed); evidence.Passed || len(ft.errors) != 1 {
		t.Errorf("a different error matched the sentinel: %v", ft.errors)
	}
	ft = &fakeT{}
	if evidence := Fact(ft, displayProbe{}.Err, errDisplayClosed); evidence.Passed {
		t.Error("a nil error matched the sentinel")
	}
	ft = &fakeT{}
	if evidence := Fact(ft, displayProbe{}.Err, nil); !evidence.Passed || len(ft.errors) != 0 {
		t.Errorf("nil error did not match nil: %v", ft.errors)
	}
}

func TestFact_WithTolerance(t *testing.T) {
	ft := &fakeT{}
	evidence := Fact(ft, displayProbe{ratio: 0.1 + 0.2}.Ratio, 0.3, WithTolerance(1e-9))
	if !evidence.Passed || len(ft.errors) != 0 {
		t.Fatalf("0.1+0.2 within 1e-9 of 0.3 failed: %v", ft.errors)
	}
	own := evidence.Observations[len(evidence.Observations)-1]
	if own.Expected != "0.3 ± 1e-09" {
		t.Errorf("Expected = %q, want the tolerance shown", own.Expected)
	}
	ft = &fakeT{}
	if evidence := Fact(ft, displayProbe{ratio: 0.31}.Ratio, 0.3, WithTolerance(0.001)); evidence.Passed || len(ft.errors) != 1 {
		t.Errorf("0.31 matched 0.3 ± 0.001: %v", ft.errors)
	}
	ft = &fakeT{}
	if evidence := Fact(ft, displayProbe{ratio: 2}.Ratio, 2, WithTolerance(0)); !evidence.Passed {
		t.Errorf("an integer want did not match an exact float: %v %s", ft.errors, ft.fatal)
	}
	refusals := map[string]func(*fakeT){
		"integer result": func(ft *fakeT) { Fact(ft, displayProbe{count: 1}.Count, 1, WithTolerance(0.5)) },
		"negative":       func(ft *fakeT) { Fact(ft, displayProbe{ratio: 1}.Ratio, 1.0, WithTolerance(-1)) },
		"duplicate":      func(ft *fakeT) { Fact(ft, displayProbe{ratio: 1}.Ratio, 1.0, WithTolerance(1), WithTolerance(2)) },
		"with Holds":     func(ft *fakeT) { Holds(ft, displayProbe{ratio: 1}.Positive, WithTolerance(1)) },
		"with a case": func(ft *fakeT) {
			rt := &fakeRecordT{fakeT: *ft, name: "TestCase"}
			Fact(rt, displayProbe{ratio: 1}.Ratio, 1.0, WithTolerance(1), WithCase(CaseContext{ID: "c"}))
			*ft = rt.fakeT
		},
	}
	for name, call := range refusals {
		ft := &fakeT{}
		call(ft)
		if !ft.fatal_ || !strings.Contains(ft.fatal, "WithTolerance") && !strings.Contains(ft.fatal, "tolerance") {
			t.Errorf("%s: want a WithTolerance refusal, got fatal=%q", name, ft.fatal)
		}
	}
}

func TestTypedValue_ErrorIsItsMessage(t *testing.T) {
	typed := typedValue(errDisplayClosed)
	if typed.Kind != "text" || typed.Text == nil || *typed.Text != "account closed" || typed.ScalarKind != "error" {
		t.Errorf("typed error = %+v, want text %q of scalar kind error", typed, "account closed")
	}
	var none *displayError
	if typed := typedValue(none); typed.Kind != "null" {
		t.Errorf("typed nil error pointer = %+v, want null", typed)
	}
}

type displayError struct{ Code int }

func (e *displayError) Error() string { return fmt.Sprintf("code %d", e.Code) }
