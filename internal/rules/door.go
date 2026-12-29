package rules

// >>>>> lang=en
// Door is a manifest opt-in as graph.lock remembers it and as the manifest says now.
//
// >>>>> lang=ru
// Door — переключатель манифеста, каким его помнит graph.lock и каким его сейчас показывает манифест.
type Door struct {
	Pinned bool
	Open   bool
}

// >>>>> lang=en
// An opt-in a domain was once seen with stays declared in its manifest
// not: Dropping an opt-in that graph.lock remembers is refused
//
// >>>>> lang=ru
// Переключатель, с которым домен однажды видели, остаётся объявленным в его манифесте
// not: Убрать переключатель, который помнит graph.lock, нельзя
func (d Door) StaysOpen() bool { return !d.Pinned || d.Open }
