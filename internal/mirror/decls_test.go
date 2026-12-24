package mirror

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

var declsModule = map[string]string{
	"go.mod": "module shop\n",
	"model/order.go": `package model

import "shop/rates"

type Zone int

const (
	Home Zone = iota + 1
	Abroad
	Unused
)

const unrelated = 1

var fees = map[Zone]int{Home: 100, Abroad: 900}

var limits map[Zone]int

func init() { limits = map[Zone]int{Home: 30} }

type Order struct{ Cents int }

// Tax in cents
func (o Order) TaxCents() int { return o.Cents * rates.VATPercent / 100 }

// Shipping in cents
func (o Order) ShippingCents() int { return fees[Abroad] + limits[Home] + rates.Current().Extra() }
`,
	"rates/rates.go": `package rates

const VATPercent = 20

type Table struct{ Base int }

const surcharge = 5

func Current() Table { return Table{Base: 1} }

func (t Table) Extra() int { return t.Base + surcharge }
`,
}

func writeModule(t *testing.T, edit func(files map[string]string)) string {
	t.Helper()
	files := map[string]string{}
	for name, body := range declsModule {
		files[name] = body
	}
	if edit != nil {
		edit(files)
	}
	root := t.TempDir()
	for name, body := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func replaceIn(name, old, new string) func(map[string]string) {
	return func(files map[string]string) {
		if !strings.Contains(files[name], old) {
			panic("fixture lacks " + old)
		}
		files[name] = strings.Replace(files[name], old, new, 1)
	}
}

func atomHash(t *testing.T, root, atom string) string {
	t.Helper()
	h, _, err := Pair(root, "rule", []string{"model/order.go:Order." + atom}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestPairFollowsDeclarationsTheAtomReaches(t *testing.T) {
	base := writeModule(t, nil)
	for name, c := range map[string]struct {
		atom    string
		edit    func(map[string]string)
		changes bool
	}{
		"const of another package": {"TaxCents", replaceIn("rates/rates.go", "= 20", "= 22"), true},
		"table value":              {"ShippingCents", replaceIn("model/order.go", "Abroad: 900", "Abroad: 950"), true},
		"table filled in init":     {"ShippingCents", replaceIn("model/order.go", "Home: 30", "Home: 31"), true},
		"const behind a method":    {"ShippingCents", replaceIn("rates/rates.go", "surcharge = 5", "surcharge = 6"), true},
		"iota neighbour added before": {"ShippingCents",
			replaceIn("model/order.go", "\tAbroad\n", "\tNear\n\tAbroad\n"), true},
		"iota base": {"ShippingCents", replaceIn("model/order.go", "iota + 1", "iota + 2"), true},
		"type of the receiver": {"TaxCents",
			replaceIn("model/order.go", "Cents int }", "Cents int64 }"), true},

		"iota neighbour added after": {"ShippingCents",
			replaceIn("model/order.go", "\tUnused\n", "\tUnused\n\tLast\n"), false},
		"unrelated const": {"TaxCents", replaceIn("model/order.go", "unrelated = 1", "unrelated = 2"), false},
		"const of another atom": {"TaxCents",
			replaceIn("model/order.go", "Abroad: 900", "Abroad: 950"), false},
		"comments and layout": {"ShippingCents", func(files map[string]string) {
			replaceIn("model/order.go", "var fees = map[Zone]int{Home: 100, Abroad: 900}",
				"// fees by zone\nvar fees = map[Zone]int{\n\tHome:   100, // near\n\tAbroad: 900,\n}")(files)
			replaceIn("model/order.go", "type Order struct{ Cents int }", "type Order struct {\n\t// total\n\tCents int\n}")(files)
		}, false},
		"CRLF": {"ShippingCents", func(files map[string]string) {
			for name, body := range files {
				files[name] = strings.ReplaceAll(body, "\n", "\r\n")
			}
		}, false},
		"declaration moved to another file": {"TaxCents", func(files map[string]string) {
			replaceIn("rates/rates.go", "const VATPercent = 20\n", "")(files)
			files["rates/a.go"] = "package rates\n\nconst VATPercent = 20\n"
		}, false},
	} {
		got := atomHash(t, writeModule(t, c.edit), c.atom) != atomHash(t, base, c.atom)
		if got != c.changes {
			t.Errorf("%s: pair hash changed = %v, want %v", name, got, c.changes)
		}
	}
}

func TestRecordsOfTheOldFingerprintReadStaleAndSayWhy(t *testing.T) {
	old := strings.Repeat("a", 64)
	g := &ontology.Graph{DomainDir: writeModule(t, nil), Requirements: []ontology.Requirement{{
		ID: "R-tax", Claim: "rule", Status: ontology.StatusSETTLED,
		ImplementedBy: []string{"model/order.go:Order.TaxCents"},
		GateSignoffs: []ontology.GateSignoff{{Stage: ontology.GateStageAcceptance,
			State: ontology.GateSignoffStateSigned, Evidence: []string{"mirror-pair:" + old}}},
	}}}
	s := Take(g, []Mark{{RequirementID: "R-tax", PairHash: old, Verdict: "matches"}})
	if len(s.Unreadable) != 0 || strings.Join(s.Stale, ",") != "R-tax" ||
		strings.Join(s.AcceptedChanged, ",") != "R-tax" || strings.Join(s.OldFingerprint, ",") != "R-tax" {
		t.Fatalf("survey = %+v", s)
	}
}

// Examples often come from a table or helper only the test uses.
var testedModule = map[string]string{
	"go.mod": "module shop\n",
	"model/order.go": `package model

type Order struct{ Cents int }

// Tax in cents
func (o Order) TaxCents() int { return o.Cents / 5 }

// Shipping in cents
func (o Order) ShippingCents() int { return 100 }

const unrelated = 1

var limit = 10

func Gross(cents int) int { return cents + markup }

const markup = 3

func (o Order) Scaled() int { return o.Cents * factor }

const factor = 2
`,
	"model/cases_test.go": `package model

const spare = 1

var cases = []Order{{Cents: 100}}

var extra []Order

func init() { extra = []Order{{Cents: 200}} }

func build(cents int) Order { return Order{Cents: cents + base} }
`,
	"model/base_test.go": `package model

const base = 0
`,
	"model/order_test.go": `package model

import (
	"testing"

	"shop/fixtures"
)

func TestTax(t *testing.T) {
	for _, o := range append(cases, extra...) {
		_ = build(o.Cents).TaxCents() + fixtures.Want + limit
		_ = build(1).ShippingCents()
	}
}
`,
	"model/export_test.go": `package model

const Exported = 4
`,
	"model/external_test.go": `package model_test

import (
	"testing"

	"shop/model"
)

var amounts = []int{100}

func TestExternal(t *testing.T) {
	for _, c := range amounts {
		_ = model.Order{Cents: c + model.Exported}.TaxCents()
		_ = model.Order{}.Scaled()
	}
}
`,
	"fixtures/want.go": `package fixtures

const Want = 20
`,
}

func testedParts(t *testing.T, edit func(map[string]string), impl, test string) (string, []Part) {
	t.Helper()
	files := maps.Clone(testedModule)
	if edit != nil {
		edit(files)
	}
	root := t.TempDir()
	for name, body := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	atoms := map[string]bool{"model/order.go:Order.TaxCents": true, "model/order.go:Order.ShippingCents": true}
	h, parts, err := Pair(root, "rule", []string{impl}, []string{test}, atoms)
	if err != nil {
		t.Fatal(err)
	}
	return h, parts
}

func TestPairFollowsDeclarationsTheTestReaches(t *testing.T) {
	const tax = "model/order.go:Order.TaxCents"
	const internal, external = "model/order_test.go:TestTax", "model/external_test.go:TestExternal"
	for name, c := range map[string]struct {
		test    string
		edit    func(map[string]string)
		changes bool
	}{
		"example table":             {internal, replaceIn("model/cases_test.go", "Cents: 100", "Cents: 101"), true},
		"table filled in init":      {internal, replaceIn("model/cases_test.go", "Cents: 200", "Cents: 201"), true},
		"helper's const":            {internal, replaceIn("model/base_test.go", "base = 0", "base = 1"), true},
		"table of another package":  {internal, replaceIn("fixtures/want.go", "= 20", "= 21"), true},
		"package var":               {internal, replaceIn("model/order.go", "limit = 10", "limit = 11"), true},
		"external test table":       {external, replaceIn("model/external_test.go", "{100}", "{101}"), true},
		"export_test const":         {external, replaceIn("model/export_test.go", "= 4", "= 5"), true},
		"method called from x_test": {external, replaceIn("model/order.go", "factor = 2", "factor = 3"), true},

		"unrelated const":      {internal, replaceIn("model/order.go", "unrelated = 1", "unrelated = 2"), false},
		"unrelated test const": {internal, replaceIn("model/cases_test.go", "spare = 1", "spare = 2"), false},
		"another atom":         {internal, replaceIn("model/order.go", "return 100", "return 101"), false},
		"comments and layout": {internal, replaceIn("model/cases_test.go", "var cases = []Order{{Cents: 100}}",
			"// examples\nvar cases = []Order{\n\t{Cents: 100}, // one\n}"), false},
		"file order": {internal, func(files map[string]string) {
			files["model/a_test.go"] = files["model/base_test.go"]
			delete(files, "model/base_test.go")
		}, false},
		"CRLF": {internal, func(files map[string]string) {
			for name, body := range files {
				files[name] = strings.ReplaceAll(body, "\n", "\r\n")
			}
		}, false},
	} {
		base, _ := testedParts(t, nil, tax, c.test)
		edited, _ := testedParts(t, c.edit, tax, c.test)
		if got := edited != base; got != c.changes {
			t.Errorf("%s: pair hash changed = %v, want %v", name, got, c.changes)
		}
	}
}

func TestPairFollowsAPlainImplementingFunction(t *testing.T) {
	_, parts := testedParts(t, nil, "model/order.go:Gross", "model/order_test.go:TestTax")
	labels := map[string]string{}
	for _, p := range parts {
		labels[p.Ref] = p.Label
	}
	for ref, want := range map[string]string{
		"model/order.go:markup":     "decl",
		"model/cases_test.go:cases": "test_decl",
		"model/order.go:limit":      "test_decl",
	} {
		if labels[ref] != want {
			t.Errorf("%s labelled %q, want %q", ref, labels[ref], want)
		}
	}
}
