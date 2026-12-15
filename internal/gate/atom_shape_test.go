package gate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const strictShapeSrc = `package model

import (
	"strings"

	"github.com/acme/money"
	"shop-spec/other"
)

type Order struct {
	Cents int
	Lines []int
	Notes string
}

// Total in cents
func (o Order) Total() int { return o.Cents }

// A note is present when it is not blank
func (o Order) HasNote() bool { return strings.TrimSpace(o.Notes) != "" }

// Discount in cents: a tenth of a total above 10000
func (o Order) Discount() int {
	if o.Total() <= 10000 {
		return 0
	} else if o.Total() > 1000000 {
		return 100000
	}
	return o.Total() / 10
}

// Size band
func (o Order) Band() string {
	switch {
	case o.Cents < 100:
		return "small"
	case o.Cents < 10000:
		return "medium"
	}
	return "large"
}

// Sum of the lines
func (o Order) LineSum() int { return sum(o.Lines) }

// Sum of the lines, on purpose in one place
//hotam:composite iteration over lines is the rule itself
func (o Order) MarkedSum() int {
	n := 0
	for _, l := range o.Lines {
		n += l
	}
	return n
}

// Sum through a helper that is composite on purpose
func (o Order) HelperSum() int { return marked(o.Lines) }

// Long body
func (o Order) Long() int {
	a := o.Cents
	b := a + 1
	c := b + 1
	d := c + 1
	e := d + 1
	return e
}

// Nested branches
func (o Order) Nested() int {
	if o.Cents > 0 {
		if o.Cents > 10 {
			return 2
		}
	}
	return 0
}

// Writes its receiver
func (o *Order) Bump() int {
	o.Cents++
	return o.Cents
}

// A copy with the total doubled
func (o Order) Doubled() Order {
	o.Cents *= 2
	return o
}

// Rounds through a library
func (o Order) Rounded() int { return money.Round(o.Cents) }

// Asks another package of the spec module
func (o Order) Other() int { return other.Value(o.Cents) }

// Uses a total
// hotam:composite spaced by mistake
func (o Order) Spaced() int { return o.Cents }

// Has a marker without a reason
//hotam:composite
func (o Order) Bare() int { return o.Cents }

// Calls an atom that is long; the long atom answers for itself
func (o Order) ViaAtom() int { return o.Long() }

func sum(xs []int) int {
	n := 0
	for _, x := range xs {
		n += x
	}
	return n
}

//hotam:composite a fold over the lines
func marked(xs []int) int {
	n := 0
	for _, x := range xs {
		n += x
	}
	return n
}
`

func loadStrictShapeFixture(t *testing.T) (*PackageFuncs, string) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "spec", "model")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "spec", "go.mod"), []byte("module shop-spec\n\ngo 1.25\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "order.go"), []byte(strictShapeSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	pkg, err := LoadPackageFuncs(root, dir)
	if err != nil {
		t.Fatal(err)
	}
	return pkg, ModulePathFor(dir)
}

func TestStrictShape(t *testing.T) {
	pkg, module := loadStrictShapeFixture(t)
	if module != "shop-spec" {
		t.Fatalf("module = %q", module)
	}
	for _, tc := range []struct {
		atom      string
		issues    []string // substrings, one per expected issue, in order
		composite []string
	}{
		{atom: "Order.Total"},
		{atom: "Order.HasNote"},
		{atom: "Order.Discount"}, // an else-if chain is one level
		{atom: "Order.Band"},
		{atom: "Order.LineSum", issues: []string{"spec/model/order.go:sum (line\x00has a loop"}},
		{atom: "Order.MarkedSum", composite: []string{"spec/model/order.go:Order.MarkedSum: iteration over lines is the rule itself"}},
		{atom: "Order.HelperSum", composite: []string{"spec/model/order.go:marked: a fold over the lines"}},
		{atom: "Order.Long", issues: []string{"has 6 statements"}},
		{atom: "Order.Nested", issues: []string{"nests a branch inside a branch"}},
		{atom: "Order.Bump", issues: []string{"changes a field of its receiver o"}},
		{atom: "Order.Rounded", issues: []string{"calls money.Round outside the standard library (github.com/acme/money)"}},
		{atom: "Order.Other", issues: []string{"calls other.Value outside the standard library (shop-spec/other)"}},
		{atom: "Order.Spaced", issues: []string{"write the composite marker as the Go directive"}},
		{atom: "Order.Bare", issues: []string{"needs a reason"}},
		{atom: "Order.ViaAtom"},
		{atom: "Order.Doubled"}, // a value receiver's copy is a functional update
	} {
		start := pkg.Lookup(tc.atom)
		if start == nil {
			t.Fatalf("%s not indexed", tc.atom)
		}
		v := pkg.StrictShape(start, module)
		var got []string
		for _, issue := range v.Issues {
			got = append(got, issue.Ref+" (line "+strconv.Itoa(issue.Line)+") "+issue.Reason)
		}
		if len(got) != len(tc.issues) {
			t.Errorf("%s: issues = %q, want %d matching %q", tc.atom, got, len(tc.issues), tc.issues)
			continue
		}
		for i, want := range tc.issues {
			for _, part := range strings.Split(want, "\x00") {
				if !strings.Contains(got[i], part) {
					t.Errorf("%s: issue %q does not mention %q", tc.atom, got[i], part)
				}
			}
		}
		if strings.Join(v.Composite, "|") != strings.Join(tc.composite, "|") {
			t.Errorf("%s: composite = %q, want %q", tc.atom, v.Composite, tc.composite)
		}
	}
}

// The marker is a Go directive: it must never reach the atom's phrase.
func TestCompositeDirectiveStaysOutOfThePhrase(t *testing.T) {
	src := "package model\n\ntype T struct{}\n\n// Sum of the lines\n//hotam:composite iteration is the rule\nfunc (T) S() int { return 0 }\n"
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "t.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	group := file.Decls[1].(*ast.FuncDecl).Doc
	phrases, docText, _, _, _, err := parseAtomPhrases(group, fset, AtomSource{Symbol: "T.S"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if docText != "Sum of the lines" || phrases[""] != "Sum of the lines" {
		t.Fatalf("phrase = %q / %q, want the marker left out", docText, phrases[""])
	}
}

// Long has the shape of an atom. While a test records it, it is checked on its
// own and ViaAtom, which only calls it, is clean; once no requirement names it,
// it is ViaAtom's helper and its six statements are ViaAtom's problem.
func TestStrictShapeFollowsADocumentedMethodNoRequirementNames(t *testing.T) {
	pkg, module := loadStrictShapeFixture(t)
	start := pkg.Lookup("Order.ViaAtom")
	pkg.LimitAtomsTo(map[string]bool{"spec/model/order.go:Order.ViaAtom": true, "spec/model/order.go:Order.Long": true})
	if v := pkg.StrictShape(start, module); len(v.Issues) != 0 {
		t.Fatalf("a recorded atom is checked on its own, not through its caller: %+v", v.Issues)
	}
	pkg.LimitAtomsTo(map[string]bool{"spec/model/order.go:Order.ViaAtom": true})
	v := pkg.StrictShape(start, module)
	if len(v.Issues) != 1 || v.Issues[0].Ref != "spec/model/order.go:Order.Long" || !strings.Contains(v.Issues[0].Reason, "has 6 statements") {
		t.Fatalf("an unrecorded documented method is a helper and joins the shape: %+v", v.Issues)
	}
}
