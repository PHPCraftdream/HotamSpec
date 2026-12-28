package invariants

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestMachineIssues_FiresOnAmbiguousAndUnreachable(t *testing.T) {
	t.Parallel()
	lc := ontology.Lifecycle{
		Slug:   "bad",
		States: []ontology.State{{Name: "a", Kind: ontology.StateKindInitial}, {Name: "b"}, {Name: "c"}, {Name: "lost"}},
		Transitions: []ontology.Transition{
			{Src: "a", Event: "go", Dst: "b"},
			{Src: "a", Event: "go", Dst: "c"},
		},
	}
	got := strings.Join(machineIssues(lc), "\n")
	for _, want := range []string{"leads two ways", `"lost" cannot be reached`} {
		if !strings.Contains(got, want) {
			t.Errorf("issues %q miss %q", got, want)
		}
	}
}

func TestCheckNoDanglingOperatorRefs_FiresOnSelfParent(t *testing.T) {
	t.Parallel()
	self := "OP-1"
	g := &ontology.Graph{
		Stakeholders: []ontology.Stakeholder{sA},
		Operators:    []ontology.Operator{{ID: "OP-1", Stakeholder: "sa", Lifecycle: "ACTIVE", Parent: &self}},
	}
	if vs := runCheck(t, "check_no_dangling_operator_refs", g); !hasViolationFor(vs, "OP-1") {
		t.Fatalf("expected a violation on the self-parented operator, got %v", vs)
	}
}
