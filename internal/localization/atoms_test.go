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

// A heading the Russian catalog translates.
func translatedHeading() Catalog { return Catalog{Language: "ru", Template: "## Status"} }

func TestAtomCatalogSupported(t *testing.T) {
	ru, de := translatedHeading(), MissingSubject("de")
	unnamed, en, upper := Catalog{Template: "## Status"}, Catalog{Language: "en", Template: "## Status"}, MissingSubject("RU")
	canon.Holds(t, unnamed.Supported, yes("catalog-language-unnamed", unnamed)...)
	canon.Holds(t, en.Supported, yes("catalog-language-en", en)...)
	canon.Holds(t, ru.Supported, yes("catalog-language-ru", ru)...)
	canon.Holds(t, de.Supported, no("catalog-language-de", de)...)
	canon.Holds(t, upper.Supported, no("catalog-language-upper-case", upper)...)
}

func TestAtomCatalogTranslated(t *testing.T) {
	known := translatedHeading()
	unknown := Catalog{Language: "ru", Template: "## No such section"}
	source := Catalog{Language: "en", Template: "## No such section"}
	canon.Holds(t, source.Translated, yes("catalog-template-in-english", source)...)
	canon.Holds(t, known.Translated, yes("catalog-template-known", known)...)
	canon.Holds(t, unknown.Translated, no("catalog-template-unknown", unknown)...)
}

func TestAtomMissingTranslationMessage(t *testing.T) {
	missing := MissingTranslation{Language: "de", Template: "## Status"}
	canon.Fact(t, missing.Message, `missing authored translation for locale "de" and template "## Status"`, yes("missing-translation-german", missing)...)
}
