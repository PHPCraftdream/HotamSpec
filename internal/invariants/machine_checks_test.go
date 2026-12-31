package invariants

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestEntityLifecycleIsAMachine(t *testing.T) {
	t.Parallel()
	states := func(more ...ontology.State) []ontology.State {
		return append([]ontology.State{{Name: "new", Kind: "initial"}, {Name: "accepted", Kind: "terminal"}, {Name: "rejected", Kind: "terminal"}}, more...)
	}
	finish := func(guard, to string) ontology.Transition {
		return ontology.Transition{Src: "new", Event: "finish", Dst: to, Guard: guard}
	}
	both := []ontology.Transition{finish("complete", "accepted"), finish("incomplete", "rejected")}
	for name, c := range map[string]struct {
		lifecycle ontology.Lifecycle
		want      string
	}{
		"guards tell the ways apart": {ontology.Lifecycle{States: states(), Transitions: both}, ""},
		"one event, two ways":        {ontology.Lifecycle{States: states(), Transitions: []ontology.Transition{finish("", "accepted"), finish("", "rejected")}}, "leads two ways"},
		"a state out of reach":       {ontology.Lifecycle{States: states(ontology.State{Name: "lost", Kind: "normal"}), Transitions: both}, `"lost" cannot be reached`},
		"a name twice":               {ontology.Lifecycle{States: states(ontology.State{Name: "new", Kind: "terminal"}), Transitions: both}, `"new" is declared twice`},
		"no name":                    {ontology.Lifecycle{States: states(ontology.State{Kind: "normal"}), Transitions: both}, "no name"},
		"an unknown kind":            {ontology.Lifecycle{States: states(ontology.State{Name: "x", Kind: "final"}), Transitions: both}, `unknown kind "final"`},
	} {
		c.lifecycle.Slug = "door"
		got := ""
		for _, v := range runCheck(t, "check_entity_type_lifecycle_wellformed", &ontology.Graph{EntityTypes: []ontology.EntityType{{Slug: "door", Lifecycle: c.lifecycle}}}) {
			got += v.Message + "\n"
		}
		if (got == "") != (c.want == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

func TestOperatorsLeadToARoot(t *testing.T) {
	t.Parallel()
	operator := func(id, parent string) ontology.Operator {
		op := ontology.Operator{ID: id, Stakeholder: "s"}
		if parent != "" {
			op.Parent = &parent
		}
		return op
	}
	for name, c := range map[string]struct {
		operators []ontology.Operator
		want      []string
	}{
		"a tree":                {[]ontology.Operator{operator("A", ""), operator("B", "A"), operator("C", "B"), operator("D", "A")}, nil},
		"two roots":             {[]ontology.Operator{operator("A", ""), operator("B", "")}, nil},
		"a ring":                {[]ontology.Operator{operator("A", "B"), operator("B", "A")}, []string{"A -> B -> A"}},
		"a ring with a tail":    {[]ontology.Operator{operator("X", "A"), operator("A", "B"), operator("B", "C"), operator("C", "A")}, []string{"A -> B -> C -> A"}},
		"two rings":             {[]ontology.Operator{operator("A", "B"), operator("B", "A"), operator("C", "D"), operator("D", "C")}, []string{"A -> B -> A", "C -> D -> C"}},
		"a parent of its own":   {[]ontology.Operator{operator("A", "A")}, []string{"not another known Operator"}},
		"a parent nobody knows": {[]ontology.Operator{operator("A", "Z")}, []string{"not another known Operator"}},
	} {
		got := runCheck(t, "check_no_dangling_operator_refs", &ontology.Graph{Stakeholders: []ontology.Stakeholder{{ID: "s"}}, Operators: c.operators})
		if len(got) != len(c.want) {
			t.Errorf("%s: %v", name, got)
			continue
		}
		for i, want := range c.want {
			if !strings.Contains(got[i].Message, want) {
				t.Errorf("%s: %q, want %q", name, got[i].Message, want)
			}
		}
	}
}
