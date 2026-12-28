package gate

import "testing"

func TestGoFlagsSetLinkerRespectsTheUsersOwnFlags(t *testing.T) {
	for flags, want := range map[string]bool{"-mod=mod": false, "-ldflags=-X=main.v=1": true} {
		t.Setenv("GOFLAGS", flags)
		if got := goFlagsSetLinker(t.TempDir()); got != want {
			t.Errorf("GOFLAGS=%q: got %v, want %v", flags, got, want)
		}
	}
}
