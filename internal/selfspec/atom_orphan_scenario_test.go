package selfspec

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/recorder/vendor"
	"github.com/PHPCraftdream/HotamSpec/internal/registry"
)

// A scenario whose ID matches no requirement appears in no generated text, and
// until now nothing said so: sync-domain and gen-spec --spec both succeeded and
// the narrative simply vanished. Discovery must refuse it and say what to do.
func TestDiscoverAtomsRefusesAScenarioThatBelongsToNoRequirement(t *testing.T) {
	if testing.Short() {
		t.Skip("atom discovery integration: executes fixture package tests; skipped in -short")
	}
	root := atomSourceFixture(t, map[string]string{
		"manifest.json":               plainAtomManifest,
		"spec/hotamspec/hotamspec.go": vendor.Source(),
		"spec/model/human.go": `package model

type Human struct{}

// age of the human
func (h Human) Age() int { return 30 }
`,
		"spec/model/human_test.go": `package model

import (
	"testing"

	"example.test/domain/hotamspec"
)

func TestAge(t *testing.T) {
	hotamspec.Fact(t, Human{}.Age, 30)
}

func TestLifeStory(t *testing.T) {
	s := hotamspec.NewScenario(t, "R-human-life-story", "A life story")
	s.Given("a human")
	s.Then("the human is thirty", Human{}.Age() == 30)
}
`,
	})
	_, err := DiscoverAtoms(root, root, registry.New[ontology.Requirement]())
	if err == nil {
		t.Fatal("a scenario with no requirement of its ID must be refused, not silently dropped")
	}
	for _, want := range []string{"R-human-life-story", "TestLifeStory"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal must name %q: %v", want, err)
		}
	}
}

func TestDiscoverAtoms_NamesStoriesAndIDsItCannotPlace(t *testing.T) {
	if testing.Short() {
		t.Skip("atom discovery integration: executes fixture package tests; skipped in -short")
	}
	files := func(story string) map[string]string {
		return map[string]string{
			"manifest.json":               plainAtomManifest,
			"spec/hotamspec/hotamspec.go": vendor.Source(),
			"spec/model/human.go":         "package model\n\ntype Human struct{}\n\n// age of the human\nfunc (h Human) Age() int { return 30 }\n",
			"spec/model/human_test.go":    "package model\n\nimport (\n\t\"testing\"\n\n\t\"example.test/domain/hotamspec\"\n)\n\nfunc TestAge(t *testing.T) { hotamspec.Fact(t, Human{}.Age, 30) }\n",
			"spec/model/story_test.go":    "package model\n\nimport (\n\t\"testing\"\n\n\t\"example.test/domain/hotamspec\"\n)\n\nconst life = \"R-human-life-story\"\n\nfunc TestLifeStory(t *testing.T) {\n\ts := hotamspec.NewScenario(t, " + story + ", \"A life story\")\n\ts.Then(\"the human is thirty\", Human{}.Age() == 30)\n}\n\nvar _ = life\n",
		}
	}
	byHand := registry.New[ontology.Requirement]()
	byHand.MustRegister("R-human-age", ontology.Requirement{ID: "R-human-age", Status: "SETTLED", ImplementedBy: []string{"spec/model/human.go:checkAge"}})
	for name, c := range map[string]struct {
		story     string
		overrides *registry.Registry[ontology.Requirement]
		want      []string
	}{
		"a story in a file of its own": {`"R-human-life-story"`, registry.New[ontology.Requirement](), []string{"R-human-life-story", "story_test.go:TestLifeStory"}},
		"its id is a constant":         {`life`, registry.New[ontology.Requirement](), []string{"R-human-life-story", "story_test.go:TestLifeStory"}},
		"an id written by hand too":    {`"R-human-age"`, byHand, []string{"R-human-age", "human.go:checkAge", "human.go:Human.Age"}},
	} {
		root := atomSourceFixture(t, files(c.story))
		_, err := DiscoverAtoms(root, root, c.overrides)
		if err == nil {
			t.Errorf("%s must be refused", name)
			continue
		}
		for _, want := range c.want {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: the refusal must name %q: %v", name, want, err)
			}
		}
	}
}

// A story is read or refused, wherever it is told and however its id is written.
func TestDiscoverAtoms_EveryStoryIsReadOrRefused(t *testing.T) {
	if testing.Short() {
		t.Skip("atom discovery integration: executes fixture package tests; skipped in -short")
	}
	const imports = "import (\n\t\"testing\"\n\n\t\"example.test/domain/hotamspec\"\n)\n\n"
	tell := func(id string) string {
		return "hotamspec.NewScenario(t, " + id + ", \"A story\").Then(\"it ends\", t != nil)"
	}
	life := func(body string) map[string]string {
		return map[string]string{"model/life_test.go": "package model\n\n" + imports + "func TestLife(t *testing.T) {\n\t" + body + "\n}\n"}
	}
	for name, c := range map[string]struct {
		story string            // in the test that records the atom
		files map[string]string // beside it
		want  []string          // of the refusal; none: accepted
	}{
		"with the atom":              {tell(`"R-human-age"`), nil, nil},
		"a known id, another test":   {"", map[string]string{"model/life_test.go": "package model\n\n" + imports + "func TestLife(t *testing.T) { " + tell(`"R-human-age"`) + " }\n"}, []string{"R-human-age", "life_test.go:TestLife", "no generated text"}},
		"a package without atoms":    {"", map[string]string{"model/life/life_test.go": "package life\n\n" + imports + "func TestLife(t *testing.T) { " + tell(`"R-lost"`) + " }\n"}, []string{"R-lost", "model/life/life_test.go:TestLife", "no requirement"}},
		"local constants of a name":  {"const id = \"R-human-age\"\n\t" + tell("id"), map[string]string{"model/life_test.go": "package model\n\n" + imports + "func TestLife(t *testing.T) {\n\tconst id = \"R-lost\"\n\t" + tell("id") + "\n}\n"}, []string{"R-lost", "life_test.go:TestLife"}},
		"a constant that is hidden":  {"id := \"R-human-age\"\n\t" + tell("id"), map[string]string{"model/ids_test.go": "package model\n\nconst id = \"R-lost\"\n\nvar _ = id\n"}, nil},
		"a constant of another file": {tell("lost"), map[string]string{"model/ids.go": "package model\n\nconst lost = \"R-lost\"\n"}, []string{"R-lost", "human_test.go:TestAge"}},
		"an id made at run time":     {tell(`"R-" + "lost"`), nil, []string{"R-lost", "human_test.go:TestAge"}},
		"made at run time, alone":    {"", life("lost := \"R-lost\"\n\t" + tell("lost")), []string{"life_test.go:TestLife", "at run time"}},
		"no id, alone":               {"", life(tell(`""`)), []string{"life_test.go:TestLife", "at run time"}},
		"put together, alone":        {"", life(tell(`"R-" + "lost"`)), []string{"R-lost", "life_test.go:TestLife"}},
		"constants for two systems":  {tell("id"), map[string]string{"model/ids.go": "package model\n\nconst id = \"R-human-age\"\n", "model/z.go": "//go:build ignore\n\npackage model\n\nconst id = \"R-lost\"\n"}, nil},
		"another NewScenario":        {"", map[string]string{"model/life_test.go": "package model\n\nimport (\n\t\"testing\"\n\n\tother \"example.test/domain/tales/hotamspec\"\n)\n\nfunc TestLife(t *testing.T) { other.NewScenario(t, \"R-lost\", \"A story\") }\n", "tales/hotamspec/h.go": "package hotamspec\n\nimport \"testing\"\n\nfunc NewScenario(t *testing.T, id, title string) {}\n"}, nil},
		"a file for another system":  {"", map[string]string{"model/life_test.go": "//go:build ignore\n\npackage model\n\n" + imports + "func TestLife(t *testing.T) { " + tell(`"R-lost"`) + " }\n"}, nil},
	} {
		files := map[string]string{
			"manifest.json":               plainAtomManifest,
			"spec/hotamspec/hotamspec.go": vendor.Source(),
			"spec/model/human.go":         "package model\n\ntype Human struct{}\n\n// age of the human\nfunc (h Human) Age() int { return 30 }\n",
			"spec/model/human_test.go":    "package model\n\n" + imports + "func TestAge(t *testing.T) {\n\thotamspec.Fact(t, Human{}.Age, 30)\n\t" + c.story + "\n}\n",
		}
		for file, text := range c.files {
			files["spec/"+file] = text
		}
		root := atomSourceFixture(t, files)
		_, err := DiscoverAtoms(root, root, registry.New[ontology.Requirement]())
		if (err == nil) != (len(c.want) == 0) {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for _, want := range c.want {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: the refusal must name %q: %v", name, want, err)
			}
		}
	}
}

// A link to one subtest does not read the story of its neighbour.
func TestTellsAboutTheLinkedSubtestOnly(t *testing.T) {
	t.Parallel()
	for link, want := range map[string][3]bool{ // the test itself, TestA/a/deep, TestA/b
		"m/a_test.go:TestA":   {true, true, true},
		"m/a_test.go:TestA/a": {false, true, false},
		"m/b_test.go:TestA":   {false, false, false},
	} {
		r := ontology.Requirement{VerifiedBy: []string{link}}
		for i, test := range []string{"m/a_test.go:TestA", "m/a_test.go:TestA/a/deep", "m/a_test.go:TestA/b"} {
			if got := tellsAbout(r, test, true); got != want[i] {
				t.Errorf("%s reads %s: %v", link, test, got)
			}
		}
		if got := tellsAbout(r, "m/a_test.go:TestA", false); got != strings.HasPrefix(link, "m/a_test.go") {
			t.Errorf("%s may read a story of TestA: %v", link, got)
		}
	}
}
