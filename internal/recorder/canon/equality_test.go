package hotamspec

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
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

func TestEq_NegativeIsNotTheLargestUnsigned(t *testing.T) {
	for _, c := range []struct{ got, want any }{{^uint64(0), -1}, {^uint(0), -1}, {uint8(255), -1}} {
		ft := &fakeT{}
		if NewScenario(ft, "R-x", "x").Eq("count", c.got, c.want) || len(ft.errors) != 1 || !strings.Contains(ft.errors[0], "want -1") {
			t.Errorf("%T: errors %v", c.got, ft.errors)
		}
	}
	if !NewScenario(&fakeT{}, "R-x", "x").Eq("count", uint64(7), 7) {
		t.Error("7 is 7 of any integer type")
	}
}

func TestEq_MapsPairEveryEntryOnce(t *testing.T) {
	a, b, c, d := 1, 1, 1, 2
	left, right := map[*int]int{&a: 7, &b: 7}, map[*int]int{&c: 7, &d: 7}
	same := map[*int]int{&c: 7, new(int): 7}
	for _, x := range []struct {
		got, want any
		equal     bool
	}{
		{left, right, false}, {right, left, false}, {left, map[*int]int{&a: 7, &c: 7}, true}, {same, same, true},
		{map[string]*int{"k": &a}, map[string]*int{"k": &b}, true}, {map[string]int{"k": 1}, map[string]int{"l": 1}, false},
	} {
		if got := NewScenario(&fakeT{}, "R-x", "x").Eq("m", x.got, x.want); got != x.equal {
			t.Errorf("Eq(%v, %v) = %v", x.got, x.want, got)
		}
	}
}

type eqNilError struct{ Msg string }

func (e *eqNilError) Error() string { return e.Msg }

func TestEq_NilErrorPointerHasNoMessage(t *testing.T) {
	var none *eqNilError
	if !NewScenario(&fakeT{}, "R-x", "x").Eq("error", none, none) {
		t.Error("nil is nil")
	}
	if got := renderValue(none); got != "<nil>" {
		t.Errorf("rendered %q", got)
	}
}

func TestFact_ToleranceNeedsAnExactWant(t *testing.T) {
	ft := &fakeT{}
	Fact(ft, eqBox[float64]{9007199254740992}.Value, int64(9007199254740993), WithTolerance(0))
	if !strings.Contains(ft.fatal, "9007199254740993") {
		t.Errorf("a float cannot hold the wanted number: fatal %q, errors %v", ft.fatal, ft.errors)
	}
	ft = &fakeT{}
	if evidence := Fact(ft, eqBox[float64]{3}.Value, 3, WithTolerance(0)); !evidence.Passed {
		t.Errorf("3 is 3: %q %v", ft.fatal, ft.errors)
	}
}

func TestRenderValue_ShowsNoAddressAndOneOrder(t *testing.T) {
	seven := 7
	for want, value := range map[string]any{
		"[7]":          []*int{&seven},
		"[[7] []]":     [][]*int{{&seven}, nil},
		"[7 a <nil>]":  []any{&seven, "a", nil},
		"map[1:a 1:b]": map[any]string{1: "b", "1": "a"},
		"[1.5 2]":      []float64{1.5, 2},
		"map[7:seven]": map[*int]string{&seven: "seven"},
	} {
		if got := renderValue(value); got != want {
			t.Errorf("rendered %q, want %q", got, want)
		}
	}
}

type eqRing struct {
	Name string
	Next *eqRing
}

// Data that leads back to itself is shown once; the same value twice is no cycle.
func TestRenderValue_StopsAtACycle(t *testing.T) {
	ring := &eqRing{Name: "a"}
	ring.Next = &eqRing{Name: "b", Next: ring}
	twice := &eqRing{Name: "c"}
	own := map[string]any{"n": 1}
	own["self"] = own
	list := []any{1, nil}
	list[1] = list
	for want, value := range map[string]any{
		"{Name:a Next:{Name:b Next:<cycle>}}":       ring,
		"[{Name:c Next:<nil>} {Name:c Next:<nil>}]": []*eqRing{twice, twice},
		"[1 <cycle>]":           list,
		"map[n:1 self:<cycle>]": own,
	} {
		if got := renderValue(value); got != want {
			t.Errorf("rendered %q, want %q", got, want)
		}
	}
	if typed := typedValue(ring); typed.Fields["Next"].Fields["Next"].ScalarKind != "cycle" {
		t.Errorf("typed form %+v", typed)
	}
	if typed := typedValue(list); typed.Items[1].ScalarKind != "cycle" {
		t.Errorf("typed form %+v", typed)
	}
	for name, value := range map[string]any{"ring": ring, "map": own, "list": list} {
		if !NewScenario(&fakeT{}, "R-x", "x").Eq(name, value, value) {
			t.Errorf("a %s equals itself", name)
		}
	}
}

// Two values built apart may each lead back to themselves.
func TestEq_SeparateCyclesAreCompared(t *testing.T) {
	ownMap := func(leaf int) any { m := map[string]any{"leaf": leaf}; m["self"] = m; return m }
	ownKeyed := func(leaf int) any { m := map[any]any{"leaf": leaf}; m[true] = m; return m }
	ownList := func(leaf int) any { l := []any{nil, leaf}; l[0] = l; return l }
	ownPointer := func(int) any { var v any; v = &v; return v }
	for name, build := range map[string]func(int) any{"map": ownMap, "keyed": ownKeyed, "list": ownList, "pointer": ownPointer} {
		if !NewScenario(&fakeT{}, "R-x", "x").Eq(name, build(1), build(1)) || !Observe(name, nil, build(1), build(1)).Passed {
			t.Errorf("%s: equal cycles differ", name)
		}
		if !Fact(&fakeT{}, eqBox[any]{build(1)}.Value, build(1)).Passed {
			t.Errorf("%s: Fact refused equal cycles", name)
		}
		if NewScenario(&fakeT{}, "R-x", "x").Eq(name, build(1), 1) {
			t.Errorf("%s: a cycle equals a number", name)
		}
		if name != "pointer" && NewScenario(&fakeT{}, "R-x", "x").Eq(name, build(1), build(2)) {
			t.Errorf("%s: another leaf was not seen", name)
		}
	}
	ft := &fakeT{}
	Fact(ft, eqBox[any]{ownPointer(0)}.Value, 1, WithTolerance(1))
	if !strings.Contains(ft.fatal, "WithTolerance needs a float") {
		t.Errorf("a cycle is no number: %q", ft.fatal)
	}
}

// The first items of a list are another list, not the list again.
func TestTypedValue_PrefixIsNoCycle(t *testing.T) {
	prefix, cycle := []any{1, nil}, []any{1, nil}
	prefix[1], cycle[1] = prefix[:1], cycle
	if got := typedValue(prefix).Items[1]; got.Kind != "array" || len(got.Items) != 1 {
		t.Errorf("the prefix reads %+v", got)
	}
	if got := renderValue(prefix); got != "[1 [1]]" {
		t.Errorf("rendered %q", got)
	}
	if Observe("x", Text("in"), prefix, cycle).Passed || NewScenario(&fakeT{}, "R-x", "x").Eq("x", prefix, cycle) {
		t.Error("a list with a prefix equals a list with itself")
	}
}

func TestEq_NaNKeysArePaired(t *testing.T) {
	n := math.NaN()
	two := func(a, b int) map[float64]int {
		m := map[float64]int{n: a}
		m[n] = b
		return m
	}
	for _, c := range []struct {
		got, want map[float64]int
		equal     bool
	}{
		{map[float64]int{n: 1}, map[float64]int{n: 1}, true}, {map[float64]int{n: 1}, map[float64]int{n: 2}, false},
		{two(1, 2), two(2, 1), true}, {two(1, 1), two(1, 2), false},
	} {
		if got := NewScenario(&fakeT{}, "R-x", "x").Eq("m", c.got, c.want); got != c.equal {
			t.Errorf("Eq(%v, %v) = %v", c.got, c.want, got)
		}
	}
}

// How the input is given says nothing about the result.
func TestObserve_InputKindKeepsTheVerdict(t *testing.T) {
	for _, c := range []struct {
		actual, expected any
		passed           bool
	}{{int64(1), uint64(1), false}, {int64(1), 1, true}, {errDisplayClosed, errDisplayClosed, true}, {Integer("1"), Integer("1"), true}} {
		for _, input := range []any{nil, "in", Text("in")} {
			if got := Observe("count", input, c.actual, c.expected).Passed; got != c.passed {
				t.Errorf("input %T: %T vs %T passed = %v", input, c.actual, c.expected, got)
			}
		}
	}
	nested := Observe("count", Text("in"), int64(1), uint64(1))
	if ft := (&fakeT{}); Fact(ft, eqBox[ObservedValue[int]]{Observed(1, nested)}.Value, 1).Passed || len(ft.errors) != 1 {
		t.Errorf("a failed observation passed: %v", ft.errors)
	}
}

func TestRenderValue_FollowsMapsInsideLists(t *testing.T) {
	seven := 7
	own := map[string]any{}
	own["self"] = own
	type held struct{ N *int }
	for want, value := range map[string]any{
		"[map[k:7]]":            []any{map[string]*int{"k": &seven}},
		"[map[7:k]]":            []map[*int]string{{&seven: "k"}},
		"[map[self:<cycle>]]":   []any{own},
		"[map[self:<cycle>] 1]": [2]any{own, 1},
		"[{N:7}]":               []any{held{&seven}},
		"[map[2:a 10:b]]":       []map[int]string{{10: "b", 2: "a"}},
	} {
		if got := renderValue(value); got != want {
			t.Errorf("rendered %q, want %q", got, want)
		}
	}
}

func TestTypedValue_RefusesToHoldItself(t *testing.T) {
	list := TypedValue{Kind: "array", Items: make([]TypedValue, 1)}
	list.Items[0] = list
	object := TypedValue{Kind: "object", Fields: map[string]TypedValue{}}
	object.Fields["self"] = object
	for _, value := range []TypedValue{list, object} {
		for name, use := range map[string]func(){
			"WithInput": func() { WithInput(value) },
			"Eq":        func() { NewScenario(&fakeT{}, "R-x", "x").Eq("v", value, value) },
			"Value":     func() { NewScenario(&fakeT{}, "R-x", "x").Value("v", value) },
		} {
			func() {
				defer func() {
					if got := fmt.Sprint(recover()); !strings.Contains(got, "holds itself") {
						t.Errorf("%s of an %s: %s", name, value.Kind, got)
					}
				}()
				use()
			}()
		}
	}
	child := Array([]TypedValue{Integer("1")})
	if got := renderValue(Array([]TypedValue{child, child})); got != "[[1], [1]]" {
		t.Errorf("a shared child rendered %q", got)
	}
}

type hiding struct{ m map[string]any }
type hidingPointer struct {
	n    *int
	name string
	nil_ *int
}

// fmt reads the fields that are not exported, by address and without end.
func TestRenderValue_HiddenFieldsAreFollowed(t *testing.T) {
	m := map[string]any{"n": 1}
	value := hiding{m}
	m["back"] = value
	one, again := 1, 1
	for want, value := range map[string]any{
		"{map[back:{<cycle>} n:1]}":   value,
		"[{map[back:{<cycle>} n:1]}]": []any{value},
		"{1 a <nil>}":                 hidingPointer{&one, "a", nil},
		"{2 b}":                       eqPairOf(2, "b"),
	} {
		if got := renderValue(value); got != want {
			t.Errorf("rendered %q, want %q", got, want)
		}
	}
	if renderValue(hidingPointer{n: &one}) != renderValue(hidingPointer{n: &again}) {
		t.Error("equal data at two addresses reads differently")
	}
	if ft := (&fakeT{}); !Fact(ft, eqBox[hiding]{value}.Value, value, WithInput(value)).Passed {
		t.Errorf("a value equals itself: %v", ft.errors)
	}
	if got := renderValue(func() int { return 1 }); got != "func() int" {
		t.Errorf("a function reads %q", got)
	}
}

func eqPairOf(n int, s string) any {
	return struct {
		n int
		s string
	}{n, s}
}

type loopError struct{ others []error }

func (*loopError) Error() string     { return "loop" }
func (e *loopError) Unwrap() []error { return append([]error{e}, e.others...) }

type endlessError struct{ n int }

func (e endlessError) Error() string { return "endless" }
func (e endlessError) Unwrap() error { return endlessError{e.n + 1} }

// An error may wrap itself: looking for another one in it still ends.
func TestEq_ErrorsThatWrapThemselves(t *testing.T) {
	for name, c := range map[string]struct {
		got   error
		equal bool
	}{
		"without the wanted one":    {&loopError{}, false},
		"the wanted one beside":     {&loopError{[]error{fmt.Errorf("at the door: %w", errDisplayClosed)}}, true},
		"a new one each time":       {endlessError{}, false},
		"wrapped twice":             {fmt.Errorf("b: %w", fmt.Errorf("a: %w", errDisplayClosed)), true},
		"joined with another error": {errors.Join(errors.New("x"), errDisplayClosed), true},
	} {
		if got := NewScenario(&fakeT{}, "R-x", "x").Eq(name, c.got, errDisplayClosed); got != c.equal {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// Two bound methods share their code, not what they return.
func TestEq_FunctionsAreNotCompared(t *testing.T) {
	type held struct{ F func() int }
	one, two := eqBox[int]{1}, eqBox[int]{2}
	for name, c := range map[string]struct {
		got, want any
		equal     bool
	}{
		"bound methods": {one.Value, two.Value, false},
		"in a field":    {held{one.Value}, held{two.Value}, false},
		"none":          {(func() int)(nil), (func() int)(nil), true},
		"none in one":   {held{}, held{}, true},
	} {
		if got := NewScenario(&fakeT{}, "R-x", "x").Eq(name, c.got, c.want); got != c.equal {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestTypedValue_MarshalOfACycleEnds(t *testing.T) {
	list := TypedValue{Kind: "array", Items: make([]TypedValue, 1)}
	list.Items[0] = list
	object := TypedValue{Kind: "object", Fields: map[string]TypedValue{}}
	object.Fields["self"] = object
	for _, value := range []TypedValue{list, object} {
		if _, err := json.Marshal(value); err == nil || !strings.Contains(err.Error(), "holds itself") {
			t.Errorf("an %s that holds itself: %v", value.Kind, err)
		}
	}
	child := Array([]TypedValue{Bytes(nil)})
	data, err := json.Marshal(Object(map[string]TypedValue{"a": child, "b": child, "c": Array(nil)}))
	if want := `{"kind":"object","fields":{"a":{"kind":"array","items":[{"kind":"bytes","encoding":"base64","bytes":""}]},"b":{"kind":"array","items":[{"kind":"bytes","encoding":"base64","bytes":""}]},"c":{"kind":"array","items":[]}}}`; err != nil || string(data) != want {
		t.Errorf("%s (%v)", data, err)
	}
}

// Values that read alike in a sentence are told apart beside it.
func TestFact_ExactValueOfAList(t *testing.T) {
	exact := func(value any) string {
		ft := &fakeT{}
		Fact(ft, eqBox[any]{value}.Value, value)
		return exactOf(value)
	}
	for _, pair := range [][2]any{{[]string{}, []string{""}}, {[]string{"a b"}, []string{"a", "b"}}} {
		if renderValue(pair[0]) != renderValue(pair[1]) || exact(pair[0]) == exact(pair[1]) {
			t.Errorf("%q and %q: %s, %s", pair[0], pair[1], exact(pair[0]), exact(pair[1]))
		}
	}
	if exact([]string{"a"}) != exact([]string{"a"}) || exact("a") != "" || exact(1) != "" {
		t.Error("only what may hide something has an exact form, and equal values share it")
	}
}
