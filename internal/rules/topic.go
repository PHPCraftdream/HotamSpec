package rules

import "slices"

// >>>>> lang=en
// Shelf is the topic of a requirement and the topics its domain's table of
// contents lists.
//
// >>>>> lang=ru
// Shelf — тема требования и темы, которые перечислены в оглавлении его домена.
type Shelf struct {
	Topic  string
	Listed []string
}

// >>>>> lang=en
// In a domain with a table of contents, a requirement that is not rejected is read under a topic the contents list
// not: A requirement without a topic, or with one the contents do not list, is refused
//
// >>>>> lang=ru
// В домене с оглавлением неотклонённое требование читают под темой, которая есть в оглавлении
// not: Требование без темы или с темой, которой нет в оглавлении, отвергается
func (s Shelf) IsInContents() bool { return slices.Contains(s.Listed, s.Topic) }
