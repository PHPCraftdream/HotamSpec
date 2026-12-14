package selfspec

import (
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/recorder/vendor"
	"github.com/PHPCraftdream/HotamSpec/internal/registry"
)

// An ordinary Go test that never calls the recorder is not an atom test and
// proves nothing the framework projects. Having one in the same file as atom
// tests used to abort discovery with "snapshot test map ... is inconsistent",
// because only recorded tests are in that map.
func TestDiscoverAtomsIgnoresAPlainTestBesideAtomTests(t *testing.T) {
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

// A plain regression test: no recorder call, so no atom.
func TestAgeIsNotNegative(t *testing.T) {
	if (Human{}).Age() < 0 {
		t.Fatal("age must not be negative")
	}
}
`,
	})
	discovered, err := DiscoverAtoms(root, root, registry.New[ontology.Requirement]())
	if err != nil {
		t.Fatalf("a plain test beside atom tests must not break discovery: %v", err)
	}
	if got := discovered.All(); len(got) != 1 || got[0].ID != "R-human-age" {
		t.Fatalf("want exactly the one recorded atom R-human-age, got %+v", got)
	}
}
