package rules

// Door is a manifest opt-in as graph.lock remembers it and as the manifest says now.
type Door struct {
	Pinned bool
	Open   bool
}

// An opt-in a domain was once seen with stays declared in its manifest
// not: Dropping an opt-in that graph.lock remembers is refused
func (d Door) StaysOpen() bool { return !d.Pinned || d.Open }
