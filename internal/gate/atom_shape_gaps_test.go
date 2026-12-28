package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func shapeReasons(t *testing.T, files map[string]string, symbol string) string {
	t.Helper()
	dir := t.TempDir()
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pkg, err := LoadPackageFuncs(dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	pf := pkg.Lookup(symbol)
	if pf == nil {
		t.Fatalf("%s not found", symbol)
	}
	var out []string
	for _, issue := range pkg.StrictShape(pf, "shop-spec").Issues {
		out = append(out, issue.Reason)
	}
	return strings.Join(out, "\n")
}

func TestStrictShape_FalseViolationsAndBypasses(t *testing.T) {
	types := "package model\n\ntype Money int\n"
	for _, tc := range []struct {
		name, src, want string
	}{
		{"conversion to a type of a file without functions", `func (o Order) Total() Money { return Money(o.Cents) }`, ""},
		{"local closure call", `func (o Order) Total() int { twice := func() int { return o.Cents * 2 }; return twice() }`, ""},
		{"type parameter conversion", `func (o Order) Total() int { return widen[int](o.Cents) }

func widen[V ~int](n int) V { return V(n) }`, ""},
		{"loop inside a closure", `func (o Order) Total() int {
	sum := func() (n int) {
		for range o.Cents {
			n++
		}
		return
	}
	return sum()
}`, "has a loop"},
		{"branch inside a closure inside a branch", `func (o Order) Total() int {
	if o.Cents > 0 {
		half := func() int {
			if o.Cents > 1 {
				return o.Cents / 2
			}
			return 0
		}
		return half()
	}
	return 0
}`, "nests a branch"},
		{"branch inside a closure after an else-if", `func (o Order) Total() int {
	if o.Cents > 9 {
		return 9
	} else if o.Cents > 5 {
		return 5
	}
	rest := func() int {
		if o.Cents > 1 {
			return 1
		}
		return 0
	}
	return rest()
}`, ""},
		{"generic call outside the standard library", `func (o Order) Total() int { return money.Parse[int](o.Cents) }`, "outside the standard library"},
	} {
		src := "package model\n\nimport \"github.com/acme/money\"\n\ntype Order struct{ Cents int }\n\nvar _ = money.X\n\n// Total in cents\n" + tc.src + "\n"
		got := shapeReasons(t, map[string]string{"model.go": src, "types.go": types}, "Order.Total")
		if tc.want == "" && got != "" || !strings.Contains(got, tc.want) {
			t.Errorf("%s: issues = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestLoadPackageFuncs_GenericReceiver(t *testing.T) {
	dir := t.TempDir()
	src := `package model

type Box[V any] struct{ V V }

// The box holds its value
func (b Box[V]) Value() V { return b.V }

type Pair[K comparable, V any] struct{ K K }

// The key of the pair
func (p *Pair[K, V]) Key() K { return p.K }
`
	if err := os.WriteFile(filepath.Join(dir, "m.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	pkg, err := LoadPackageFuncs(dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, symbol := range []string{"Box.Value", "Pair.Key"} {
		if pf := pkg.Lookup(symbol); pf == nil || !pf.Atom {
			t.Errorf("generic atom %s is not found", symbol)
		}
	}
}
