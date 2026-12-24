package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestExternal_StrictAtomShape walks atom_shape "strict" through a consumer
// domain: the corpus library lands under it unchanged; an atom that hides a
// loop is refused with the line and the way out named; marking it
// //hotam:composite lands it and shows it as shape debt; dropping the flag
// afterwards is caught by the one-way lock.
func TestExternal_StrictAtomShape(t *testing.T) {
	if testing.Short() {
		t.Skip("external e2e: builds a real binary and runs go test + several hotam subprocesses; skipped in -short")
	}
	t.Parallel()
	files := corpusSpecFiles(t, filepath.Join(corpusRoot, "library", "spec"))
	h := newForeignProject(t, "library", `"atom_shape": "strict", "conformance": {"rule_cases": true}`, files)
	h.land()

	shelf := `
// Shelf is a row of books.
type Shelf struct{ Books []Book }

// Copies on the shelf across all its books
func (s Shelf) Copies() int {
	n := 0
	for _, b := range s.Books {
		n += b.Available()
	}
	return n
}
`
	shelfTest := `
func TestShelfCopies(t *testing.T) {
	hotamspec.Fact(t, Shelf{[]Book{{Copies: 2}, {Copies: 3, OnLoan: 1}}}.Copies, 4, c("shelf-two-books"))
}
`
	write := func(rel, text string) {
		t.Helper()
		if err := os.WriteFile(h.file(rel), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("model/library.go", files["model/library.go"]+shelf)
	write("model/library_test.go", files["model/library_test.go"]+shelfTest)

	// gaps reads a rule before it is synced.
	if out := h.hotam(h.proj, "gaps", "R-shelf-copies", "--domain", h.domain); !strings.Contains(out, "claim: Copies on the shelf") || !strings.Contains(out, "not in graph.json") {
		t.Fatalf("gaps must see an atom that is not synced yet:\n%s", out)
	}

	dry, _ := h.runIn(h.proj, h.bin, "sync-domain", "--domain", h.domain)
	for _, want := range []string{"check_atom_shape_strict", "R-shelf-copies", "Shelf.Copies (line", "has a loop", "//hotam:composite <reason>"} {
		if !strings.Contains(dry, want) {
			t.Fatalf("a loop inside an atom must be refused under atom_shape strict, naming %q:\n%s", want, dry)
		}
	}

	marked := strings.Replace(shelf,
		"// Copies on the shelf across all its books\n",
		"// Copies on the shelf across all its books\n//hotam:composite the sum over books is the rule itself\n", 1)
	write("model/library.go", files["model/library.go"]+marked)
	h.land()
	if out := h.hotam(h.proj, "req", "show", "R-shelf-copies", "--domain", h.domain); !strings.Contains(out, "claim: Copies on the shelf across all its books") {
		t.Fatalf("the composite marker must stay out of the claim:\n%s", out)
	}
	if out := h.hotam(h.proj, "what-now", "--domain", h.domain); !strings.Contains(out, "atom-shape-debt") || !strings.Contains(out, "Shelf.Copies: the sum over books is the rule itself") {
		t.Fatalf("a composite atom must show as shape debt:\n%s", out)
	}

	// A bare example of an object with state is a violation; its rule case is not.
	write("model/library.go", files["model/library.go"]+`
// Shelf is a row of books.
type Shelf struct{ Books []Book }

// Copies on the shelf across all its books
func (s Shelf) Copies() int { return len(s.Books) * 2 }
`)
	write("model/library_test.go", files["model/library_test.go"]+strings.Replace(shelfTest, `, c("shelf-two-books")`, "", 1))
	// (The requirement already exists, so a write would carry it as old debt.)
	if out, _ := h.runIn(h.proj, h.bin, "all-violations", "--domain", h.domain); !strings.Contains(out, "check_atom_shape_strict") || !strings.Contains(out, "reads as a law") {
		t.Fatalf("an example taken for a law must be refused under atom_shape strict:\n%s", out)
	}
	write("model/library.go", files["model/library.go"]+marked)
	write("model/library_test.go", files["model/library_test.go"]+shelfTest)

	manifest := filepath.Join(h.domain, "manifest.json")
	raw, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifest, []byte(strings.Replace(string(raw), `"atom_shape": "strict", `, "", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, _ := h.runIn(h.proj, h.bin, "all-violations", "--domain", h.domain); !strings.Contains(out, "check_atom_shape_ratchet") {
		t.Fatalf("dropping atom_shape strict after it was observed must be caught:\n%s", out)
	}
}
