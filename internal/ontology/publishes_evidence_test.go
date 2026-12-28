package ontology

import "testing"

func TestPublishesEvidence(t *testing.T) {
	t.Parallel()
	rules := &ConformanceConfig{RuleCases: true}
	for name, c := range map[string]struct {
		g    Graph
		want bool
	}{
		"a domain with rule cases": {Graph{Conformance: rules}, true},
		"the engine's own domain":  {Graph{Conformance: rules, SelfHosting: true}, false},
		"no conformance":           {Graph{}, false},
	} {
		if got := c.g.PublishesEvidence(); got != c.want {
			t.Errorf("%s: PublishesEvidence = %v, want %v", name, got, c.want)
		}
	}
}
