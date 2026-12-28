package localization

import "fmt"

// Catalog is an atomic facade over the authored service catalogs for one
// exact (language, template) pair. It exists so the self-executing atom
// pipeline can bind zero-argument methods over the package-level
// Supported/Lookup entry points without changing their signatures.
type Catalog struct {
	Language string
	Template string
}

// Service text exists in English, also when no language is named, and in every language with a catalog
// not: A language without a catalog has no service text
func (c Catalog) Supported() bool { return Supported(c.Language) }

// A service text can be written in English, its source, and in a language that has an authored translation of it
// not: A text without an authored translation is refused, never replaced by English
func (c Catalog) Translated() bool {
	_, err := Lookup(c.Language, c.Template)
	return err == nil
}

// MissingSubject returns a Catalog whose language has no authored catalog,
// for negative-path atoms and tests.
func MissingSubject(language string) Catalog {
	return Catalog{Language: language, Template: "## Status"}
}

// The missing-translation error names the locale and template
func (e *MissingTranslation) Message() string {
	return fmt.Sprintf("missing authored translation for locale %q and template %q", e.Language, e.Template)
}
