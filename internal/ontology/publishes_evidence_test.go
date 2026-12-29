package ontology

import "testing"

func TestPublishesEvidence(t *testing.T) {
	t.Parallel()
	on, off := true, false
	rules := &ConformanceConfig{RuleCases: true}
	for name, c := range map[string]struct {
		g    Graph
		want bool
	}{
		"a domain with rule cases": {Graph{Conformance: rules}, true},
		"the engine's own domain":  {Graph{Conformance: rules, SelfHosting: true}, true},
		"asked for":                {Graph{Conformance: &ConformanceConfig{RuleCases: true, EvidencePages: &on}}, true},
		"switched off":             {Graph{Conformance: &ConformanceConfig{RuleCases: true, EvidencePages: &off}}, false},
		"asked for without rules":  {Graph{Conformance: &ConformanceConfig{EvidencePages: &on}}, false},
		"no conformance":           {Graph{}, false},
	} {
		if got := c.g.PublishesEvidence(); got != c.want {
			t.Errorf("%s: PublishesEvidence = %v, want %v", name, got, c.want)
		}
	}
}
