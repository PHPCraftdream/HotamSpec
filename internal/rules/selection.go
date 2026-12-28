package rules

// Selection is what a target names as its enforcers and which of them resolve to no test.
type Selection struct {
	Enforcers  []string
	Unresolved []string
}

// A targeted test selection is trusted only when the target names its enforcers and each resolves to a test
// not: Any doubt about a targeted selection runs the full suite instead
func (s Selection) IsConfident() bool { return s.NamesEnforcers() && s.ResolvesAll() }

func (s Selection) NamesEnforcers() bool { return len(s.Enforcers) > 0 }

func (s Selection) ResolvesAll() bool { return len(s.Unresolved) == 0 }
