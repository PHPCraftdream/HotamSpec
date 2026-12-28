package loader

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// docs/MANIFEST-REFERENCE.md lists every manifest key.
func TestManifestReferenceNamesEveryKey(t *testing.T) {
	t.Parallel()
	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", "MANIFEST-REFERENCE.md"))
	if err != nil {
		t.Fatal(err)
	}
	manifest := reflect.TypeOf(DomainManifest{})
	for i := 0; i < manifest.NumField(); i++ {
		key, _, _ := strings.Cut(manifest.Field(i).Tag.Get("json"), ",")
		if key != "" && !strings.Contains(string(doc), "`"+key+"`") {
			t.Errorf("docs/MANIFEST-REFERENCE.md does not list %q", key)
		}
	}
}
