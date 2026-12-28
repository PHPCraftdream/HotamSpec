package generator

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestConstitutionIndexFollowsTheListedTopics(t *testing.T) {
	t.Parallel()
	g := loadFixtureGraph(t)
	if block := BuildConstitutionBlock(g, "shop", false); strings.Contains(block, "Read by topic") {
		t.Fatalf("a domain without topics has no topic pages:\n%s", block)
	}
	g.Topics = []ontology.Topic{{ID: "rules", Title: "House rules"}, {ID: "unused", Title: "Unused"}}
	for i := range g.Requirements {
		g.Requirements[i].Topic = "rules"
	}
	block := BuildConstitutionBlock(g, "shop", false)
	if !strings.Contains(block, "SPEC.md` lists the pages") || !strings.Contains(block, "House rules (") || strings.Contains(block, "Unused") || strings.Contains(block, "Other (") {
		t.Fatalf("the index must follow the listed topics:\n%s", block)
	}
}
