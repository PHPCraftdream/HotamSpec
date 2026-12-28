package localization

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

// yes and no make one example of a rule from the object it is asked about.
func yes(id string, object any) []canon.Evidence {
	return []canon.Evidence{canon.WithCase(canon.CaseContext{ID: id}), canon.WithInput(object)}
}

func no(id string, object any) []canon.Evidence { return append(yes(id, object), canon.Expect(false)) }

func TestAtomCatalogSupported(t *testing.T) {
	ru, de := Catalog{Language: "ru", Template: "## Status"}, MissingSubject("de")
	canon.Holds(t, ru.Supported, yes("catalog-language-ru", ru)...)
	canon.Holds(t, de.Supported, no("catalog-language-de", de)...)
}

func TestAtomCatalogTranslated(t *testing.T) {
	known := Catalog{Language: "ru", Template: "## Status"}
	unknown := Catalog{Language: "ru", Template: "## No such section"}
	canon.Holds(t, known.Translated, yes("catalog-template-known", known)...)
	canon.Holds(t, unknown.Translated, no("catalog-template-unknown", unknown)...)
}

func TestAtomMissingTranslationMessage(t *testing.T) {
	err := &MissingTranslation{Language: "de", Template: "## Status"}
	canon.Fact(t, err.Message, `missing authored translation for locale "de" and template "## Status"`)
}
