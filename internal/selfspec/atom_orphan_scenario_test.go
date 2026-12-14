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
