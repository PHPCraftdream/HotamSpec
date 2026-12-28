package ontology

import (
	"path"
	"strings"
)

// Topic is one entry of a domain's table of contents (manifest "topics"), in
// reading order.
type Topic struct {
	ID     string        `json:"id"`
	Title  string        `json:"title"`
	Titles LocalizedText `json:"titles,omitempty"`
}

// TitleIn is the title in a language, the plain one when it has no translation.
func (t Topic) TitleIn(language string) string {
	if title := t.Titles[language]; title != "" {
		return title
	}
	return t.Title
}

// TopicOf is the topic a requirement is read under: its own, else the name of
// the file its first method lives in ("internal/rules/state_machine.go" is
// "state-machine").
func TopicOf(r Requirement) string {
	if r.Topic != "" || len(r.ImplementedBy) == 0 {
		return r.Topic
	}
	file, _, _ := strings.Cut(r.ImplementedBy[0], ":")
	name := strings.TrimSuffix(path.Base(strings.ReplaceAll(file, `\`, "/")), ".go")
	return strings.ReplaceAll(name, "_", "-")
}

func TopicIDs(g *Graph) []string {
	ids := make([]string, len(g.Topics))
	for i, topic := range g.Topics {
		ids[i] = topic.ID
	}
	return ids
}
