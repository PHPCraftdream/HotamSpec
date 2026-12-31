package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/query"
	hotamspec "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
	recordervendor "github.com/PHPCraftdream/HotamSpec/internal/recorder/vendor"
	"github.com/PHPCraftdream/HotamSpec/internal/registry"
	"github.com/PHPCraftdream/HotamSpec/internal/selfspec"
)

const bothWaysToday = "2026-12-29"

// syncWay is one small domain and the command that takes its requirements from
// code to the graph: sync-domain for a consumer, sync-self for the engine.
type syncWay struct {
	command   string
	root      string
	domainDir string
	run       func(t *testing.T, args []string) (stdout, stderr string, err error)
}

func (w syncWay) graphText(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(graphPathForDomain(w.domainDir))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func (w syncWay) show(t *testing.T) string {
	t.Helper()
	out, _, err := w.run(t, []string{"--domain", w.domainDir})
	if err != nil {
		t.Fatalf("%s shows the change: %v\n%s", w.command, err, out)
	}
	return out
}

func (w syncWay) confirm(t *testing.T, hash string) error {
	t.Helper()
	_, _, err := w.run(t, []string{"--domain", w.domainDir, "--today", bothWaysToday, "--confirm-hash", hash})
	return err
}

// swapSelfRegistry makes entries the registry compiled into the engine until the
// test ends. The caller must not be parallel.
func swapSelfRegistry(t *testing.T, entries ...ontology.Requirement) {
	t.Helper()
	old := selfspec.Requirements
	t.Cleanup(func() { selfspec.Requirements = old })
	setSelfRegistry(entries...)
}

func setSelfRegistry(entries ...ontology.Requirement) {
	reg := registry.New[ontology.Requirement]()
	for _, r := range entries {
		reg.MustRegister(r.ID, r)
	}
	selfspec.Requirements = reg
}

// newSelfHostingWay is a small project that hosts the engine's own domain: its
// code lies in the root module, beside the sources sync-self compares itself to.
func newSelfHostingWay(t *testing.T, manifest map[string]any, owner string, files map[string]string) syncWay {
	t.Helper()
	root, domainDir := initDomainUnderRoot(t, "post", bothWaysToday)
	files["go.mod"] = "module example.test/root\n\ngo 1.25\n"
	sources, err := selfspec.SourceFiles.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range sources {
		data, err := selfspec.SourceFiles.ReadFile(source.Name())
		if err != nil {
			t.Fatal(err)
		}
		files["internal/selfspec/"+source.Name()] = string(data)
	}
	manifest["self_hosting"] = true
	finishWay(t, root, domainDir, manifest, owner, files)
	return syncWay{command: "sync-self", root: root, domainDir: domainDir, run: runSyncSelf}
}

func finishWay(t *testing.T, root, domainDir string, manifest map[string]any, owner string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	keys := map[string]json.RawMessage{}
	for key, value := range manifest {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		keys[key] = raw
	}
	mergeCorpusManifest(t, filepath.Join(domainDir, "manifest.json"), keys)
	g := &ontology.Graph{Stakeholders: []ontology.Stakeholder{{ID: owner, Name: "Owner", DeclOrder: 1}}}
	if err := loader.WriteGraph(graphPathForDomain(domainDir), g); err != nil {
		t.Fatal(err)
	}
}

// Not parallel: the engine's registry is one variable of the program.
func TestSync_WritesOnlyWhatWasShown(t *testing.T) {
	if testing.Short() {
		t.Skip("runs both sync commands several times; skipped in -short")
	}
	s := hotamspec.NewScenario(t, "R-sync-writes-what-was-shown", "Both sync commands show a change first and write only the change that was shown")
	s.In("ru", "Обе команды синхронизации сначала показывают изменение и записывают только показанное")

	fx := newSyncDomainFixture(t)
	consumer := syncWay{command: "sync-domain", root: fx.root, domainDir: fx.domainDir, run: runSyncDomain}
	entry := ontology.Requirement{
		ID: "R-fixture-one", Claim: "the fixture component shall behave predictably", Owner: "fixture-owner", Status: "SETTLED",
		Why: syncDomainFixtureDefaultWhy, Enforcement: "PROSE", Enforceability: "INHERENTLY_PROSE",
		CreatedAt: "2026-01-01", SettledAt: "2026-01-01", DeclOrder: 1,
	}
	swapSelfRegistry(t, entry)
	self := newSelfHostingWay(t, map[string]any{}, "fixture-owner", map[string]string{})
	ways := []syncWay{consumer, self}
	both := func(what string, holds func(w syncWay) bool) bool {
		all := true
		for _, w := range ways {
			if !holds(w) {
				t.Errorf("%s: not so: %s", w.command, what)
				all = false
			}
		}
		return all
	}
	then := func(what, translated string, holds func(w syncWay) bool) {
		s.Then(what, both(what, holds))
		s.In("ru", translated)
	}
	untouched, hash := map[string]string{}, map[string]string{}
	for _, w := range ways {
		untouched[w.command] = w.graphText(t)
	}
	same := func(w syncWay) bool { return w.graphText(t) == untouched[w.command] }
	s.Given("a consumer's domain and the engine's own, each with a requirement in its code that its graph does not have yet")
	s.In("ru", "домен потребителя и собственный домен движка; в коде каждого есть требование, которого ещё нет в графе")

	s.When("the sync of each is run without a confirmation")
	s.In("ru", "синхронизацию каждого запускают без подтверждения")
	then("the new requirement is shown", "новое требование показано", func(w syncWay) bool {
		out := w.show(t)
		hash[w.command] = extractDiffHash(t, out)
		return strings.Contains(out, "[ADDED] R-fixture-one")
	})
	then("the graph is untouched", "граф не тронут", same)

	fx.rewriteRequirementWhy(t, "the reason was changed after the change was shown")
	entry.Why = "the reason was changed after the change was shown"
	setSelfRegistry(entry)
	s.When("the code changes after that, and the change shown earlier is confirmed")
	s.In("ru", "после этого код меняется, а подтверждают изменение, показанное раньше")
	then("the write is refused", "запись отвергнута", func(w syncWay) bool {
		err := w.confirm(t, hash[w.command])
		return err != nil && strings.Contains(err.Error(), "diff changed since PRESENT")
	})
	then("the graph is still untouched", "граф по-прежнему не тронут", same)

	s.When("the change is shown again and that one is confirmed")
	s.In("ru", "изменение показывают снова и подтверждают именно его")
	then("the requirement is in the graph, with the changed reason", "требование есть в графе, с изменённым обоснованием", func(w syncWay) bool {
		if err := w.confirm(t, extractDiffHash(t, w.show(t))); err != nil {
			t.Fatalf("%s: %v", w.command, err)
		}
		g, err := loader.LoadGraph(graphPathForDomain(w.domainDir))
		return err == nil && len(g.Requirements) == 1 && g.Requirements[0].Why == entry.Why
	})
	then("its history says which command created it", "его история называет команду, которая его создала", func(w syncWay) bool {
		g, err := loader.LoadGraph(graphPathForDomain(w.domainDir))
		return err == nil && len(g.Requirements) == 1 && len(g.Requirements[0].History) == 1 && g.Requirements[0].History[0].Summary == "created via "+w.command
	})
	s.When("nothing changes and the sync is run once more")
	s.In("ru", "ничего не меняется, и синхронизацию запускают ещё раз")
	then("there is nothing to write", "записывать нечего", func(w syncWay) bool { return strings.Contains(w.show(t), "no differences") })
}

const bothWaysModel = `package model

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

const bothWaysTest = `package model

import (
	"testing"

	hotamspec "RECORDER"
)

var heavy, light = Parcel{Grams: 40000}, Parcel{Grams: 500}

func TestParcelIsTooHeavy(t *testing.T) {
	hotamspec.Holds(t, heavy.IsTooHeavy, hotamspec.WithCase(hotamspec.CaseContext{ID: "heavy"}), hotamspec.WithInput(heavy))
	hotamspec.Holds(t, light.IsTooHeavy, hotamspec.WithCase(hotamspec.CaseContext{ID: "light"}), hotamspec.WithInput(light), hotamspec.Expect(false))
}

func TestParcelPrice(t *testing.T) {
	hotamspec.Fact(t, light.Price, 105, hotamspec.WithCase(hotamspec.CaseContext{ID: "price"}), hotamspec.WithInput(light))
}
`

const bothWaysRegistry = `package spec

import hotamontology "post-spec/hotamontology"

var Requirements = hotamontology.New[hotamontology.Requirement]()

func init() {
	Requirements.MustRegister("R-shipping-price", hotamontology.Requirement{
		ID: "R-shipping-price", Why: "The tariff of the carrier.", ImplementedBy: []string{"spec/model/parcel.go:Parcel.Price"},
	})
	Requirements.MustRegister("R-engine-checks", hotamontology.Requirement{
		ID: "R-engine-checks", Owner: "sender", Status: "SETTLED", Why: "Every check of the engine serves a requirement.",
		ClaimTexts:  hotamontology.LocalizedText{"en": "The engine's checks are in force", "ru": "Проверки движка действуют"},
		Enforcement: "ENFORCED", Enforceability: "ENFORCEABLE", EnforcedBy: CHECKS,
	})
}
`

// engineChecks is a hand-written requirement both ways hold: the engine asks its
// own domain to have a requirement for every check.
func engineChecks() ontology.Requirement {
	r := ontology.Requirement{
		ID: "R-engine-checks", Owner: "sender", Status: "SETTLED", Why: "Every check of the engine serves a requirement.",
		ClaimTexts:  ontology.LocalizedText{"en": "The engine's checks are in force", "ru": "Проверки движка действуют"},
		Enforcement: "ENFORCED", Enforceability: "ENFORCEABLE",
	}
	for _, check := range invariants.All.All() {
		r.EnforcedBy = append(r.EnforcedBy, check.Name)
	}
	return r
}

func bothWaysSettings() map[string]any {
	return map[string]any{
		"self_executing_atoms": true, "languages": []string{"en", "ru"}, "default_language": "en",
		"conformance": map[string]any{"rule_cases": true}, "atom_defaults": map[string]any{"owner": "sender", "status": "SETTLED"},
	}
}

// newConsumerWay is a consumer's project with the parcel model, set up by the
// commands a consumer runs.
func newConsumerWay(t *testing.T, manifest map[string]any) syncWay {
	t.Helper()
	root, domainDir := initDomainUnderRoot(t, "post", bothWaysToday)
	manifest["requirements_authority"] = loader.RequirementsAuthorityCode // as init-project sets it
	finishWay(t, root, domainDir, manifest, "sender", map[string]string{
		"domains/post/spec/go.mod":               "module post-spec\n\ngo 1.25\n",
		"domains/post/spec/requirements.go":      strings.Replace(bothWaysRegistry, "CHECKS", fmt.Sprintf("%#v", engineChecks().EnforcedBy), 1),
		"domains/post/spec/model/parcel.go":      bothWaysModel,
		"domains/post/spec/model/parcel_test.go": strings.Replace(bothWaysTest, "RECORDER", "post-spec/hotamspec", 1),
	})
	_, recorderErr := vendorRecorder(domainDir)
	_, ontologyErr := vendorOntology(domainDir)
	_, dumpErr := scaffoldRegistrydump(domainDir)
	if err := errors.Join(recorderErr, ontologyErr, dumpErr); err != nil {
		t.Fatal(err)
	}
	return syncWay{command: "sync-domain", root: root, domainDir: domainDir, run: runSyncDomain}
}

// One model goes through the real commands of both ways: the sync that shows,
// the sync that writes, a sync with nothing to do and gen-spec --spec. Not
// parallel: the engine's registry is one variable of the program.
func TestSelfHostingGoesThroughTheSameCommands(t *testing.T) {
	if testing.Short() {
		t.Skip("runs both sync commands and gen-spec on fixture projects; skipped in -short")
	}
	consumer := newConsumerWay(t, bothWaysSettings())
	swapSelfRegistry(t, ontology.Requirement{
		ID: "R-shipping-price", Why: "The tariff of the carrier.", ImplementedBy: []string{"internal/model/parcel.go:Parcel.Price"},
	}, engineChecks())
	manifest := bothWaysSettings()
	manifest["self_executing_atom_packages"] = []string{"internal/model"}
	manifest["atom_recorder_import_path"] = "example.test/root/internal/recorder/canon"
	self := newSelfHostingWay(t, manifest, "sender", map[string]string{
		"internal/recorder/canon/hotamspec.go": recordervendor.Source(),
		"internal/model/parcel.go":             bothWaysModel,
		"internal/model/parcel_test.go":        strings.Replace(bothWaysTest, "RECORDER", "example.test/root/internal/recorder/canon", 1),
	})

	got := map[string]map[string]string{}
	for _, w := range []syncWay{consumer, self} {
		shown := w.show(t)
		if !strings.Contains(shown, "[ADDED] R-parcel-is-too-heavy") || !strings.Contains(shown, "[ADDED] R-shipping-price") {
			t.Fatalf("%s must show both rules:\n%s", w.command, shown)
		}
		if err := w.confirm(t, extractDiffHash(t, shown)); err != nil {
			t.Fatalf("%s: %v", w.command, err)
		}
		if again := w.show(t); !strings.Contains(again, "no differences") {
			t.Errorf("%s after a sync finds something to do:\n%s", w.command, again)
		}
		if _, _, err := genSpec(w.domainDir, resolveClaudeMDPath(w.domainDir, ""), bothWaysToday, "", true); err != nil {
			t.Fatalf("gen-spec after %s: %v", w.command, err)
		}
		got[w.command] = publishedByWay(t, w)
		checkCardFollowsPhrase(t, w)
	}
	mine, theirs := got[self.command], got[consumer.command]
	var names []string
	for name := range mine {
		names = append(names, name)
	}
	for name := range theirs {
		if _, both := mine[name]; !both {
			t.Errorf("only a consumer gets %s", name)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		text, both := theirs[name]
		if !both {
			t.Errorf("only the engine's own domain gets %s", name)
		} else if strings.HasPrefix(name, "MODELS") {
			// A consumer's tree also holds its registry; the model is the same.
			if a, b := modelSection(mine[name]), modelSection(text); a == "" || a != b {
				t.Errorf("%s differs\nengine's own:\n%s\nconsumer:\n%s", name, a, b)
			}
		} else if claims, mixed := mixedPages[name]; mixed {
			for _, claim := range claims {
				if !strings.Contains(mine[name], claim) || !strings.Contains(text, claim) {
					t.Errorf("%s must show %q both ways: engine's own %t, consumer %t", name, claim, strings.Contains(mine[name], claim), strings.Contains(text, claim))
				}
			}
		} else if text != mine[name] {
			t.Errorf("%s differs\nengine's own:\n%s\nconsumer:\n%s", name, mine[name], text)
		}
	}
	for name := range mixedPages {
		if !slices.Contains(names, name) {
			t.Errorf("no page %s to compare", name)
		}
	}
	if len(names) < 12 || !strings.Contains(mine["spec/ru/model.md"], "Посылку тяжелее 30 килограммов отправить нельзя") {
		t.Errorf("the comparison saw too little: %v", names)
	}
}

// checkCardFollowsPhrase: `hotam req show` judges an atom whose requirement has an
// id of its own by the phrase in the code, before and after a sync.
func checkCardFollowsPhrase(t *testing.T, w syncWay) {
	t.Helper()
	want := func(when, state string) {
		t.Helper()
		g, err := loadReqDomain(w.domainDir)
		if err != nil {
			t.Fatal(err)
		}
		card, err := query.ShowRequirement(g, "R-shipping-price")
		if err != nil {
			t.Fatal(err)
		}
		if card.State != state {
			t.Errorf("%s, %s: the card says %s (%s), want %s", w.command, when, card.State, card.StateReason, state)
		}
	}
	want("after a sync", "PROVEN")
	path := filepath.Join(w.root, "domains", "post", "spec", "model", "parcel.go")
	if w.command == "sync-self" {
		path = filepath.Join(w.root, "internal", "model", "parcel.go")
	}
	reworded := strings.Replace(bothWaysModel, "Shipping price in cents", "Price of shipping in cents", 1)
	if err := os.WriteFile(path, []byte(reworded), 0o644); err != nil {
		t.Fatal(err)
	}
	want("with a reworded phrase", "STALE")
	if err := w.confirm(t, extractDiffHash(t, w.show(t))); err != nil {
		t.Fatalf("%s: %v", w.command, err)
	}
	want("after the next sync", "PROVEN")
}

// modelSection is the part of MODELS.md about the model's file.
func modelSection(text string) string {
	_, rest, _ := strings.Cut(text, "## `CODE/parcel.go`")
	section, _, _ := strings.Cut(rest, "\n## ")
	return strings.TrimSpace(section)
}

// mixedPages hold hand-written requirements beside atoms. Their layout is the one
// intended difference between the documents (R-atom-rule-page-reads-for-analyst),
// so each is checked for the claims it has to show.
var mixedPages = map[string][]string{
	"SPEC.md":         {"A parcel heavier than 30 kilograms cannot be shipped", "Shipping price in cents", "The engine's checks are in force"},
	"SPEC.ru.md":      {"Посылку тяжелее 30 килограммов отправить нельзя", "Цена отправки в центах", "Проверки движка действуют"},
	"spec/root.md":    {"The engine's checks are in force"},
	"spec/ru/root.md": {"Проверки движка действуют"},
}

var (
	bothWaysUpwards = regexp.MustCompile(`(\.\./)+`)
	hashes          = regexp.MustCompile(`"\w+_sha256":"[0-9a-f]+"`) // they cover the import path of the code
)

// publishedByWay reads the graph and every generated document of w, with the
// place of the code and the name of the command made equal.
func publishedByWay(t *testing.T, w syncWay) map[string]string {
	t.Helper()
	same := strings.NewReplacer(
		"example.test/root/internal/model", "MODEL", "post-spec/model", "MODEL",
		"domains/post/spec/model", "CODE", "internal/model", "CODE", "spec/model", "CODE", "sync-self", "sync-domain")
	normal := func(text string) string {
		return hashes.ReplaceAllString(bothWaysUpwards.ReplaceAllString(same.Replace(text), "../"), "HASH")
	}
	out := map[string]string{"graph.json": normal(w.graphText(t))}
	for path, data := range listFilesWithBytes(t, filepath.Join(w.domainDir, "docs", "gen")) {
		name := strings.Replace(path, "internal/", "", 1)
		out[name] = normal(string(data))
	}
	return out
}
