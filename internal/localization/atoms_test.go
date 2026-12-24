package localization

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

// One recorded atom per bool method: each canon.Holds/Fact maps 1:1 to an
// atom, and the derived ID is R-<receiver>-<method>. A second Holds on the
// same method with Expect(false) derives the SAME ID but the `not:` claim,
// which the discovery merge guard rejects as a conflicting subject. Negative
// paths therefore stay as plain asserts; the `not:` doc phrase remains for
// fact-mode false values.

func TestAtomCatalogSupported(t *testing.T) {
	ru, de := Catalog{Language: "ru", Template: "## Status"}, MissingSubject("de")
	s := canon.NewScenario(t, "R-catalog-supported", "The catalog covers the language")
	s.Given("a catalog for ru and a catalog for de", "covered", ru.Language, "not covered", de.Language)
	if !s.Then("the catalog does not cover de", !de.Supported()) {
		t.Errorf("MissingSubject(%q).Supported() = true, want false", de.Language)
	}
	canon.Holds(t, ru.Supported)
}

func TestAtomCatalogTranslated(t *testing.T) {
	known := Catalog{Language: "ru", Template: "## Status"}
	unknown := Catalog{Language: "ru", Template: "## No such section"}
	s := canon.NewScenario(t, "R-catalog-translated", "The template has an authored translation")
	s.Given("a ru catalog and the template it translates", "language", known.Language, "template", known.Template)
	canon.Holds(t, known.Translated)
	if _, err := Lookup(unknown.Language, unknown.Template); err == nil {
		t.Errorf("Lookup(%q, %q) = nil error, want missing-translation", unknown.Language, unknown.Template)
	}
}

func TestAtomMissingTranslationMessage(t *testing.T) {
	err := &MissingTranslation{Language: "de", Template: "## Status"}
	s := canon.NewScenario(t, "R-missing-translation-message", "The missing-translation error names the locale and template")
	s.Given("a missing translation", "locale", err.Language, "template", err.Template)
	canon.Fact(t, err.Message, `missing authored translation for locale "de" and template "## Status"`)
}
