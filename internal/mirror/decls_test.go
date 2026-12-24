package mirror

import (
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
