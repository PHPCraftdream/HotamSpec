package proposal

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// refusedUntouched applies ps as one batch: refused with want, the files as they were.
func refusedUntouched(t *testing.T, path, want string, ps ...Proposal) {
	t.Helper()
	read := func() []byte {
		graph, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		lock, err := os.ReadFile(loader.LockPath(path))
		if err != nil {
			t.Fatal(err)
		}
		return append(graph, lock...)
	}
	before := read()
	if err := ApplyBatch(path, today, ps, nil, nil); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("batch: %v, want %q", err, want)
	}
	if !bytes.Equal(before, read()) {
		t.Error("a refused proposal changed the files")
	}
}

// What is written must load again: names given twice would not.
func TestApply_WritesOnlyWhatLoadsAgain(t *testing.T) {
	t.Parallel()
	path := writeTempGraph(t, entityInstanceBaseGraph())
	twice := validEntityInstanceProposal()
	twice.ID, twice.FieldValues = "ENT-feature-flag-2", [][2]string{{"owner", "sa"}, {"owner", "outsider"}}
	refusedUntouched(t, path, `names "owner" twice`, twice)
	refusedUntouched(t, path, `names "owner" twice`, validEntityInstanceProposal(), twice)
	door := ProposedEntityType{
		Slug: "door", Description: "a door", Why: "to enter",
		States: []EntityTypeState{{Name: "OPEN", Kind: ontology.StateKindInitial}},
		Fields: []EntityTypeField{{Name: "owner", Kind: "string"}, {Name: "owner", Kind: "string"}},
	}
	refusedUntouched(t, path, `names "owner" twice`, door)

	if err := Apply(path, today, validEntityInstanceProposal()); err != nil {
		t.Fatal(err)
	}
	reload(t, path)
	if ok, err := loader.VerifyLock(path); !ok || err != nil {
		t.Errorf("lock: %v %v", ok, err)
	}
}

func TestProposedEntityInstance_KeepsEveryValueOrRefuses(t *testing.T) {
	t.Parallel()
	for values, ok := range map[string]bool{
		`[["owner","A"],["note",""]]`: true, `null`: true, `[]`: true,
		`[["owner","A","B"]]`: false, `[["owner"]]`: false, `[["owner",null]]`: false, `[[null,"A"]]`: false, `[null]`: false,
	} {
		var p ProposedEntityInstance
		if err := json.Unmarshal([]byte(`{"id":"ENT-a","Field\u005fvalues":`+values+`}`), &p); (err == nil) != ok {
			t.Errorf("%s: %v", values, err)
		}
	}
}
