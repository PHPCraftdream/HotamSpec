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

// The catalog covers the language
// not: The catalog does not cover the language
func (c Catalog) Supported() bool { return Supported(c.Language) }

// The template has an authored translation
// not: The template has no authored translation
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
