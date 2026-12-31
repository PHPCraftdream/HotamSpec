package loader

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func put(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// What the decoder would bend into shape is refused before it is lost.
func TestLoadGraph_RefusesWhatItWouldLose(t *testing.T) {
	t.Parallel()
	entity := func(values string) string {
		return `{"schema_version":3,"entity_types":[{"slug":"door","fields":[{"name":"owner","kind":"text"}]}],"entities":[{"id":"ENT-door-1","entity_type":"door","state":"open","field_values":` + values + `}]}`
	}
	for name, c := range map[string]struct{ graph, want string }{
		"pairs":                {entity(`[["owner","S-ok"],["note",""]]`), ""},
		"no values":            {entity(`null`), ""},
		"three elements":       {entity(`[["owner","S-ok","extra"]]`), "ENT-door-1: field_values[0] must be a pair"},
		"one element":          {entity(`[["owner","S-ok"],["note"]]`), "field_values[1] must be a pair"},
		"a null":               {entity(`[["owner",null]]`), "must be a pair"},
		"a name given twice":   {entity(`[["owner","S-ok"],["owner","S-missing"]]`), `duplicate name "owner"`},
		"a field twice":        {`{"entity_types":[{"slug":"door","fields":[{"name":"owner","kind":"text"},{"name":"owner","kind":"text"}]}]}`, `duplicate name "owner"`},
		"no version":           {`{}`, ""},
		"an old version":       {`{"schema_version":1}`, ""},
		"a negative version":   {`{"schema_version":-1}`, "schema_version -1"},
		"null":                 {`null`, "want a JSON object"},
		"a list":               {`[]`, "want a JSON object"},
		"a version not so far": {`{"schema_version":99}`, "newer than this hotam"},
	} {
		_, err := LoadGraph(put(t, t.TempDir(), "graph.json", c.graph))
		if (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
	if GraphHasNoNodes([]byte("null")) || !GraphHasNoNodes([]byte(" {}")) {
		t.Error("null is a broken file, not an empty graph")
	}
}

// Both readers take the whole file and exact names.
func TestLoadManifest_ReadsTheWholeFileByExactNames(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{
		`{"profile":"atoms","gen_profile":"full"}`:    "",
		`{"profile":"atoms","gen_profile":"full"} {}`: "invalid character",
		`{"profile":"atoms","GEN_PROFILE":"full"}`:    `"gen_profile"`,
		`{"Self_Executing_Atoms":false}`:              `"self_executing_atoms"`,
		`{"Parent":null}`:                             `"parent"`,
		`{"_note":"kept"}`:                            "",
	} {
		path := put(t, t.TempDir(), "manifest.json", text)
		for name, load := range map[string]func(string) (*DomainManifest, error){"LoadManifest": LoadManifest, "LoadManifestIfPresent": LoadManifestIfPresent} {
			m, err := load(path)
			if (err == nil) != (want == "") || err != nil && !strings.Contains(err.Error(), want) {
				t.Errorf("%s of %s: %v, want %q", name, text, err, want)
			}
			if err == nil && m.Profile != "" && m.GenProfile != "full" {
				t.Errorf("%s of %s: gen_profile %q", name, text, m.GenProfile)
			}
		}
	}
}

// A flag the profile sets and the domain turns off stays off after a write.
func TestWriteManifest_KeepsWhatOverridesTheProfile(t *testing.T) {
	t.Parallel()
	for _, text := range []string{
		`{"profile":"atoms"}`,
		`{"profile":"atoms","self_executing_atoms":false,"requirements_authority":"","discipline":""}`,
		`{"profile":"atoms","discipline":"","gen_profile":"full"}`,
		`{"discipline":"full"}`,
	} {
		dir := t.TempDir()
		before, err := LoadManifest(put(t, dir, "manifest.json", text))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "written.json")
		if err := WriteManifest(path, before); err != nil {
			t.Fatal(err)
		}
		after, err := LoadManifest(path)
		if err != nil {
			t.Fatal(err)
		}
		before.parentDeclared, after.parentDeclared = false, false
		if !reflect.DeepEqual(before, after) {
			written, _ := os.ReadFile(path)
			t.Errorf("%s became\n%s", text, written)
		}
	}
}
