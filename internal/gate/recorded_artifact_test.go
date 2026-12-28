package gate

import (
	"reflect"
	"testing"
)

func TestArtifactsOfKeepsATestAndItsSubtests(t *testing.T) {
	t.Parallel()
	var run RecordingResult
	for _, raw := range []string{`{"test":"TestFee"}`, `{"test":"TestFee/rush"}`, `{"test":"TestFeeOther"}`, `{"test":5}`, `{`} {
		run.Artifacts = append(run.Artifacts, newRecordedArtifact("", []byte(raw)))
	}
	run.Artifacts = append(run.Artifacts, RecordedArtifact{RawJSON: []byte(`{"test":"TestFee/late"}`)})
	for name, result := range map[string]RecordingResult{"recorded": run, "cloned": cloneRecordingResult(run)} {
		var got []string
		for _, artifact := range result.ArtifactsOf("TestFee") {
			test, _ := artifact.TestName()
			got = append(got, test)
		}
		if want := []string{"TestFee", "TestFee/rush", "TestFee/late"}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %v, want %v", name, got, want)
		}
	}
	if _, ok := run.Artifacts[4].TestName(); ok {
		t.Error("broken JSON names no test")
	}
}
