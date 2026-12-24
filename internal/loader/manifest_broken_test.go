package loader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadGraph_BrokenManifestIsAnError(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, manifest, want string }{
		{"unknown profile", `{"profile":"atmos","parent":null}`, "profile"},
		{"broken JSON", "{\n\"discipline\": \"full\",\n}", "line 3"},
		{"wrong type", `{"require_provenance":"yes"}`, "require_provenance"},
		{"empty file", ``, "manifest.json"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			graphPath := filepath.Join(dir, "graph.json")
			writeBrokenFixture(t, graphPath, `{"schema_version":3}`)
			writeBrokenFixture(t, filepath.Join(dir, "manifest.json"), tc.manifest)
			_, err := LoadGraph(graphPath)
			if err == nil || !strings.Contains(err.Error(), "manifest.json") || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("LoadGraph error = %v, want manifest.json and %q", err, tc.want)
			}
		})
	}
}

func writeBrokenFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
