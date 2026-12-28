package rules

import "slices"

// Shelf is the topic of a requirement and the topics its domain's table of
// contents lists.
type Shelf struct {
	Topic  string
	Listed []string
}

// In a domain with a table of contents, a requirement that is not rejected is read under a topic the contents list
// not: A requirement without a topic, or with one the contents do not list, is refused
func (s Shelf) IsInContents() bool { return slices.Contains(s.Listed, s.Topic) }
