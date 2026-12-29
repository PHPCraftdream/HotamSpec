package loader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestManifestTopics(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ manifest, want string }{
		"valid":         {`{"topics":[{"id":"parcels","title":"Parcels"},{"id":"late-fees","title":"Late fees"}]}`, ""},
		"bad id":        {`{"topics":[{"id":"Late fees","title":"Late fees"}]}`, "lower-case words"},
		"duplicate":     {`{"topics":[{"id":"a","title":"A"},{"id":"a","title":"B"}]}`, "duplicate"},
		"no title":      {`{"topics":[{"id":"a","title":" "}]}`, "no title"},
		"two languages": {`{"languages":["en","ru"],"default_language":"en","topics":[{"id":"parcels","title":"Parcels","titles":{"ru":"Посылки"}},{"id":"late-fees","title":"Late fees","titles":{"en":"Late fees","ru":"Пени"}}]}`, ""},
		"untranslated":  {`{"languages":["en","ru"],"default_language":"en","topics":[{"id":"a","title":"A","titles":{"en":"A"}}]}`, `language "ru"`},
	} {
		path := filepath.Join(t.TempDir(), "manifest.json")
		if err := os.WriteFile(path, []byte(tc.manifest), 0o644); err != nil {
			t.Fatal(err)
		}
		m, err := LoadManifest(path)
		if tc.want == "" {
			if err != nil || len(m.Topics) != 2 || m.Topics[1].ID != "late-fees" {
				t.Errorf("%s: %v, %+v", name, err, m)
			}
		} else if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want %q", name, err, tc.want)
		}
	}
}
