package invariants

import (
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestCheckRequirementTopicListed(t *testing.T) {
	t.Parallel()
	g := &ontology.Graph{Requirements: []ontology.Requirement{
		{ID: "R-own", Status: "SETTLED", Topic: "fees"},
		{ID: "R-by-file", Status: "SETTLED", ImplementedBy: []string{"spec/model/parcel.go:Parcel.Fee"}},
		{ID: "R-typo", Status: "DRAFT", Topic: "fee"},
		{ID: "R-none", Status: "SETTLED"},
		{ID: "R-gone", Status: "REJECTED"},
	}}
	if vs := runCheck(t, "check_requirement_topic_listed", g); len(vs) != 0 {
		t.Fatalf("a domain without topics promises nothing, got %v", vs)
	}
	g.Topics = []ontology.Topic{{ID: "parcel", Title: "Parcels"}, {ID: "fees", Title: "Fees"}}
	vs := runCheck(t, "check_requirement_topic_listed", g)
	if len(vs) != 2 || !hasViolationFor(vs, "R-typo") || !hasViolationFor(vs, "R-none") {
		t.Fatalf("want violations for R-typo and R-none only, got %v", vs)
	}
}
