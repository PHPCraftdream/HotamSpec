package localization

import "fmt"

// >>>>> lang=en
// Catalog is a service text and the language it is wanted in.
//
// >>>>> lang=ru
// Catalog — служебный текст и язык, на котором он нужен.
type Catalog struct {
	Language string
	Template string
}

// >>>>> lang=en
// Service text exists in English, also when no language is named, and in every language with a catalog
// not: A language without a catalog has no service text
//
// >>>>> lang=ru
// Служебный текст есть на английском, в том числе когда язык не назван, и на каждом языке с каталогом
// not: На языке без каталога служебного текста нет
func (c Catalog) Supported() bool { return Supported(c.Language) }

// >>>>> lang=en
// A service text can be written in English, its source, and in a language that has an authored translation of it
// not: A text without an authored translation is refused, never replaced by English
//
// >>>>> lang=ru
// Служебный текст можно написать на английском, языке его источника, и на языке, где есть его авторский перевод
// not: Текст без авторского перевода отвергается и никогда не заменяется английским
func (c Catalog) Translated() bool { return c.isSource() || c.hasTranslation() }

func (c Catalog) isSource() bool { return c.Language == "" || c.Language == "en" }

func (c Catalog) hasTranslation() bool {
	_, ok := catalogs[c.Language][c.Template]
	return ok
}

// MissingSubject returns a Catalog whose language has no authored catalog,
// for negative-path atoms and tests.
func MissingSubject(language string) Catalog {
	return Catalog{Language: language, Template: "## Status"}
}

// >>>>> lang=en
// The missing-translation error names the locale and template
//
// >>>>> lang=ru
// Ошибка о недостающем переводе называет язык и шаблон
func (e *MissingTranslation) Message() string {
	return fmt.Sprintf("missing authored translation for locale %q and template %q", e.Language, e.Template)
}
