package selfspec

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/recorder/vendor"
	"github.com/PHPCraftdream/HotamSpec/internal/registry"
)

const parityModel = `package model

// >>>>> lang=en
// Parcel is what a sender hands over.
// >>>>> lang=ru
// Parcel — то, что сдаёт отправитель.
type Parcel struct{ Grams int }

// >>>>> lang=en
// A parcel heavier than 30 kilograms cannot be shipped
// not: A parcel up to 30 kilograms can be shipped
// >>>>> lang=ru
// Посылку тяжелее 30 килограммов отправить нельзя
// not: Посылку до 30 килограммов отправить можно
func (p Parcel) IsTooHeavy() bool { return p.Grams > 30000 }

// >>>>> lang=en
// Shipping price in cents
// >>>>> lang=ru
// Цена отправки в центах
func (p Parcel) Price() int { return 100 + p.Grams/100 }
`

const parityTest = `package model

import (
	"testing"

	hotamspec "RECORDER"
)

func example(id string, p Parcel) []hotamspec.Evidence {
	return []hotamspec.Evidence{hotamspec.WithCase(hotamspec.CaseContext{ID: id}), hotamspec.WithInput(p)}
}

func TestParcel(t *testing.T) {
	heavy, light := Parcel{Grams: 40000}, Parcel{Grams: 500}
	hotamspec.Holds(t, heavy.IsTooHeavy, example("heavy", heavy)...)
	hotamspec.Holds(t, light.IsTooHeavy, append(example("light", light), hotamspec.Expect(false))...)
	hotamspec.Fact(t, light.Price, 105, example("price", light)...)
	s := hotamspec.NewScenario(t, "R-parcel-is-too-heavy", "A heavy parcel is refused")
	s.In("ru", "Тяжёлую посылку не принимают")
	s.When("a parcel of 40 kilograms is weighed")
	s.In("ru", "взвешивают посылку в 40 килограммов")
	s.Then("it is refused", heavy.IsTooHeavy())
	s.In("ru", "её не принимают")
}
`

type parityResult struct {
	requirements string
	pages        map[string]string
	err          string
}

// The engine's own domain keeps its code in the root module and a consumer in
// spec/. The same model must give both the same requirements, pages and errors.
func TestSelfHostingGivesWhatAConsumerGets(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the tests of small fixture modules; skipped in -short")
	}
	t.Parallel()
	edit := func(old, new string) func(string) string {
		return func(s string) string {
			if !strings.Contains(s, old) {
				t.Fatalf("the fixture has no %q", old)
			}
			return strings.Replace(s, old, new, 1)
		}
	}
	same := func(s string) string { return s }
	// The recorder's package is called hotamspec, the directory it lies in may not be.
	unnamed := func(change func(string) string) func(string) string {
		return func(s string) string { return edit("hotamspec \"RECORDER\"", "\"RECORDER\"")(change(s)) }
	}
	const never = "\n\nfunc TestNever(t *testing.T) {\n\tif p := (Parcel{}); p.Grams > 0 {\n\t\thotamspec.Fact(t, p.Price, 100)\n\t}\n}\n"
	silent := func(s string) string { return s + never }
	for name, tc := range map[string]struct {
		model, test func(string) string
		shows       string // what the result must contain, so an empty pair cannot pass
	}{
		"as written":           {same, same, "Посылку тяжелее 30 килограммов отправить нельзя"},
		"changed phrase":       {edit("Shipping price in cents", "Postage in cents"), same, "Postage in cents"},
		"changed code":         {edit("100 + p.Grams/100", "200 + p.Grams/100"), edit("light.Price, 105", "light.Price, 205"), "205"},
		"failed example":       {edit("> 30000", "> 50000"), same, "failed or skipped"},
		"missing translation":  {edit("// >>>>> lang=ru\n// Цена отправки в центах\n", ""), same, "missing language block"},
		"half-worded scenario": {same, edit("\ts.In(\"ru\", \"её не принимают\")\n", ""), "failed or skipped"},
		"no name given":        {same, unnamed(same), "Посылку тяжелее 30 килограммов отправить нельзя"},
		"a silent test":        {same, silent, "produced no recording"},
		"no name, silent":      {same, unnamed(silent), "produced no recording"},
		"no name, lost story":  {same, unnamed(edit("\"R-parcel-is-too-heavy\"", "\"R-parcel-lost\"")), "belongs to no requirement"},
		"scenario of no rule":  {same, edit("\"R-parcel-is-too-heavy\"", "\"R-parcel-lost\""), "belongs to no requirement"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			model, test := tc.model(parityModel), tc.test(parityTest)
			self, consumer := runParity(t, true, model, test), runParity(t, false, model, test)
			if self.err != consumer.err {
				t.Fatalf("errors differ\nself-hosting: %s\nconsumer:     %s", self.err, consumer.err)
			}
			if self.requirements != consumer.requirements {
				t.Errorf("requirements differ\nself-hosting: %s\nconsumer:     %s", self.requirements, consumer.requirements)
			}
			if len(self.pages) != len(consumer.pages) {
				t.Errorf("pages differ: %d and %d", len(self.pages), len(consumer.pages))
			}
			all := self.err + self.requirements
			for page, text := range self.pages {
				all += text
				if text != consumer.pages[page] {
					t.Errorf("page %s differs\nself-hosting:\n%s\nconsumer:\n%s", page, text, consumer.pages[page])
				}
			}
			if self.err == "" && len(self.pages) != 4 {
				t.Errorf("want an index and a rule page per language, got %d", len(self.pages))
			}
			if !strings.Contains(all, tc.shows) {
				t.Errorf("the result does not show %q:\n%s", tc.shows, all)
			}
		})
	}
}

func runParity(t *testing.T, selfHosting bool, model, test string) parityResult {
	t.Helper()
	root := t.TempDir()
	domainDir, pkg, recorder, module := root, "spec/model", "example.test/domain/hotamspec", "example.test/domain"
	files := map[string]string{
		"spec/go.mod":                 "module " + module + "\n\ngo 1.22\n",
		"spec/hotamspec/hotamspec.go": vendor.Source(),
	}
	g := &ontology.Graph{
		SelfHosting: selfHosting, SelfExecutingAtoms: true,
		Languages: []string{"en", "ru"}, DefaultLanguage: "en",
		Conformance: &ontology.ConformanceConfig{RuleCases: true},
	}
	manifest := map[string]any{
		"self_hosting": selfHosting, "self_executing_atoms": true, "parent": nil,
		"languages": g.Languages, "default_language": "en",
		"conformance":   map[string]any{"rule_cases": true},
		"atom_defaults": map[string]any{"owner": "sender", "status": "SETTLED"},
	}
	if selfHosting {
		domainDir, pkg, recorder, module = filepath.Join(root, "domains", "post"), "internal/model", "example.test/root/internal/recorder/canon", "example.test/root/internal"
		files = map[string]string{
			"go.mod":                               "module example.test/root\n\ngo 1.22\n",
			"internal/recorder/canon/hotamspec.go": vendor.Source(),
		}
		g.SelfExecutingAtomPackages, g.AtomRecorderImportPath = []string{pkg}, recorder
		manifest["self_executing_atom_packages"], manifest["atom_recorder_import_path"] = g.SelfExecutingAtomPackages, recorder
	}
	g.DomainDir = domainDir
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	files[pkg+"/parcel.go"] = model
	files[pkg+"/parcel_test.go"] = strings.Replace(test, "RECORDER", recorder, 1)
	for name, body := range files {
		writeParityFile(t, filepath.Join(root, filepath.FromSlash(name)), body)
	}
	writeParityFile(t, filepath.Join(domainDir, "manifest.json"), string(raw))

	common := parityNormalizer(root, pkg, module)
	overrides := registry.New[ontology.Requirement]()
	overrides.MustRegister("R-shipping-price", ontology.Requirement{
		ID: "R-shipping-price", Why: "The tariff of the carrier.", ImplementedBy: []string{pkg + "/parcel.go:Parcel.Price"},
	})
	reg, err := DiscoverAtomsFor(g, overrides)
	if err != nil {
		text := common(err.Error())
		// The rest is the output of go test, which names its own temporary files.
		if head, _, cut := strings.Cut(text, "failed or skipped"); cut {
			text = head + "failed or skipped"
		}
		return parityResult{err: text}
	}
	if _, err := SyncGraphFrom(g, reg, "2026-12-29", "sync"); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.MarshalIndent(g.Requirements, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	docs, err := gate.BuildSpecDocumentsFromRows(g, gate.CollectSpecRows(g))
	if err != nil {
		t.Fatal(err)
	}
	pages := map[string]string{}
	for name, text := range docs {
		pages[strings.Replace(name, "internal/", "", 1)] = common(text)
	}
	return parityResult{requirements: common(string(encoded)), pages: pages}
}

var (
	upwards = regexp.MustCompile(`(\.\./)+`)
)

// parityNormalizer drops the one intended difference, where the code lies.
func parityNormalizer(root, pkg, module string) func(string) string {
	replace := strings.NewReplacer(filepath.ToSlash(root), "ROOT", root, "ROOT", module, "MODULE", filepath.FromSlash(pkg), "PKG", pkg, "PKG", strings.TrimPrefix(pkg, "spec/")+"`", "PKG`")
	return func(s string) string { return upwards.ReplaceAllString(replace.Replace(s), "../") }
}

func writeParityFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// An entry about an atom says only what the code and atom_defaults do not.
func TestAtomEntriesHoldOnlyWhatIsNotDerived(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../domains/hotam-spec-self/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Defaults struct{ Owner, Status string } `json:"atom_defaults"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	atoms := 0
	for _, r := range Requirements.All() {
		if r.Status == ontology.StatusREJECTED || r.Claim != "" || len(r.ClaimTexts) > 0 || !gate.AtomLinkShaped(r.ImplementedBy) {
			continue
		}
		atoms++
		for field, repeated := range map[string]bool{
			"Owner":          r.Owner == manifest.Defaults.Owner,
			"Status":         r.Status == manifest.Defaults.Status,
			"Enforcement":    r.Enforcement == ontology.EnforcementENFORCED,
			"Enforceability": r.Enforceability == ontology.EnforceabilityENFORCEABLE,
			"DeclOrder":      r.DeclOrder != 0,
			"VerifiedBy":     len(r.VerifiedBy) > 0,
			"Assumptions":    r.Assumptions != nil && len(r.Assumptions) == 0,
			"Relations":      r.Relations != nil && len(r.Relations) == 0,
			"SourceRefs":     r.SourceRefs != nil && len(r.SourceRefs) == 0,
		} {
			if repeated {
				t.Errorf("%s: leave %s out, it is derived or empty", r.ID, field)
			}
		}
	}
	if atoms == 0 {
		t.Fatal("no atom entry was read")
	}
}
