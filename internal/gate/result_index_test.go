package gate

import (
	"fmt"
	"reflect"
	"testing"
)

// The index gives what going through the whole run gives, in the same order.
func TestResultIndexAnswersLikeTheWholeRun(t *testing.T) {
	t.Parallel()
	artifact := func(test string, n int) RecordedArtifact {
		return newRecordedArtifact("", fmt.Appendf(nil, `{"test":%q,"n":%d}`, test, n))
	}
	plain := RecordingResult{
		TestVerdicts: []TestVerdict{
			{"TestA", "pass"}, {"TestA/x", "pass"}, {"TestA/x/deep", "skip"}, {"TestA/y", "fail"}, {"TestAB", "pass"},
			{"TestB", "pass"}, {"TestB/x", "pass"}, {"TestC/x", "pass"}, {"TestD", "skip"}, {"TestE", "fail"}, {"TestE", "pass"},
		},
		Artifacts: []RecordedArtifact{
			artifact("TestB/x", 1), artifact("TestA/x/deep", 2), artifact("TestA", 3), artifact("TestAB", 4), artifact("TestA/x", 5), {RawJSON: []byte("{")},
		},
	}
	indexed := plain.indexed()
	if indexed.usableIndex() == nil {
		t.Fatal("no index")
	}
	for _, test := range []string{"TestA", "TestA/x", "TestA/x/deep", "TestA/y", "TestAB", "TestB", "TestB/x", "TestC", "TestC/x", "TestD", "TestE", "TestF", "", "TestA/"} {
		if got, want := indexed.Verdict(test), plain.Verdict(test); got != want {
			t.Errorf("%q: %q, want %q", test, got, want)
		}
		if got, want := indexed.ArtifactsOf(test), plain.ArtifactsOf(test); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: %v, want %v", test, got, want)
		}
	}
	// A copy with other contents is not answered from the old index.
	other := indexed
	other.TestVerdicts = []TestVerdict{{"TestA", "pass"}}
	if got := other.Verdict("TestA"); got != "pass" {
		t.Errorf("the copy: %q", got)
	}
	if got := indexed.Verdict("TestA"); got != "fail" {
		t.Errorf("the original: %q", got)
	}
}

func TestSnapshotRunsAreIndexed(t *testing.T) {
	root, _ := markingFixture(t)
	snapshot, err := sessionForTest(t).CollectAtomExecutionSnapshotForPackages(markingGraph(root, "TestA"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.PackageRuns["model"].usableIndex() == nil {
		t.Error("every check goes through the whole run")
	}
}
