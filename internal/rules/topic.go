package rules

import "slices"

// Shelf is the topic of a requirement and the topics its domain's table of
// contents lists.
type Shelf struct {
	Topic  string
	Listed []string
}

// A requirement is read under a topic that the domain's table of contents lists
// not: A requirement without a topic, or with one the contents do not list, is refused
func (s Shelf) IsInContents() bool { return slices.Contains(s.Listed, s.Topic) }
