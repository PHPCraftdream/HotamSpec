package rules

// >>>>> lang=en
// Selection is what a target names as its enforcers and which of them resolve to no test.
//
// >>>>> lang=ru
// Selection — какие проверки цель называет своим обеспечением и какие из них не ведут ни к одному тесту.
type Selection struct {
	Enforcers  []string
	Unresolved []string
}

// >>>>> lang=en
// A targeted test selection is trusted only when the target names its enforcers and each resolves to a test
// not: Any doubt about a targeted selection runs the full suite instead
//
// >>>>> lang=ru
// Целевому выбору тестов доверяют, только когда цель называет свои проверки и каждая из них ведёт к тесту
// not: При любом сомнении в целевом выборе запускается полный набор
func (s Selection) IsConfident() bool { return s.NamesEnforcers() && s.ResolvesAll() }

func (s Selection) NamesEnforcers() bool { return len(s.Enforcers) > 0 }

func (s Selection) ResolvesAll() bool { return len(s.Unresolved) == 0 }
