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
		"escaped name":         {strings.Replace(entity(`[["owner","S-ok","extra"]]`), `field_values`, `field\u005fvalues`, 1), "must be a pair"},
		"another case":         {strings.Replace(entity(`[["owner","S-ok","extra"]]`), `field_values`, `FIELD_VALUES`, 1), "must be a pair"},
		"a key twice":          {`{"requirements":[{"id":"R-1"}],"requirements":[]}`, "the key requirements is given twice"},
		"a key in two cases":   {`{"requirements":[],"Requirements":[]}`, "the key Requirements is given twice"},
		"a key twice inside":   {`{"axes":[{"slug":"a"},{"slug":"b","sl\u0075g":"c"}]}`, "the key axes[1].slug is given twice"},
		"a field in two cases": {`{"requirements":[{"id":"R-a","ID":"R-b"}]}`, "the key requirements[0].ID is given twice"},
		"values in two cases":  {entity(`[["owner","A","extra"]],"FIELD_VALUES":[["owner","B"]]`), "entities[0].FIELD_VALUES is given twice"},
		"no name twice":        {entity(`[["","A"],["","B"]]`), `duplicate name ""`},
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
		`{"profile":"atoms","gen_profile":"full"}`:               "",
		`{"profile":"atoms","gen_profile":"full"} {}`:            "invalid character",
		`{"profile":"atoms","GEN_PROFILE":"full"}`:               `"gen_profile"`,
		`{"Self_Executing_Atoms":false}`:                         `"self_executing_atoms"`,
		`{"Parent":null}`:                                        `"parent"`,
		`{"_note":"kept"}`:                                       "",
		`{"discipline":"full","discipline":""}`:                  "the key discipline is given twice",
		`{"profile":"atoms","discipline":null}`:                  `"discipline" must not be null`,
		`{"profile":"atoms","self_executing_atoms":null}`:        `"self_executing_atoms" must not be null`,
		`{"profile":"atoms","requirements_authority":null}`:      `"requirements_authority" must not be null`,
		`{"conformance":{"rule_cases":true,"RULE_CASES":false}}`: "conformance.RULE_CASES is given twice",
		`{"conformance":{"RULE_CASES":null}}`:                    "must not be null",
		`{"gen_profile":null}`:                                   `"gen_profile" must not be null`,
		`{"parent":null}`:                                        "",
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

// true, then false would read as "never pinned" and the next write would lose the pin.
func TestLock_RefusesAPinGivenTwice(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	graph := put(t, dir, "graph.json", `{}`)
	digest, err := sha256File(graph)
	if err != nil {
		t.Fatal(err)
	}
	for text, ok := range map[string]bool{
		`{"sha256":"` + digest + `"}`: true,
		`{"sha256":"` + digest + `","discipline_full_observed":true,"discipline_full_observed":false}`: false,
		`{"sha256":"` + digest + `","discipline_full_observed":true,"diſcipline_full_observed":false}`: false,
	} {
		put(t, dir, "graph.lock", text)
		if verified, err := VerifyLock(graph); verified != ok || (err == nil) != ok {
			t.Errorf("VerifyLock of %s: %v, %v", text, verified, err)
		}
		if err := WriteLock(graph, "x"); (err == nil) != ok {
			t.Errorf("WriteLock over %s: %v", text, err)
		}
	}
}

func TestCheckRepeatedKeys(t *testing.T) {
	t.Parallel()
	many := make([]string, 100)
	for i := range many {
		many[i] = `"k` + strings.Repeat("x", i) + `":[1,{"a":"}\\\"]"},-2.5e3,true]`
	}
	for text, want := range map[string]string{
		`{}`: "", `[]`: "", `null`: "", ` 7 `: "", `"a"`: "",
		`{"a":{"b":1},"c":{"b":1}}`:                    "",
		`{"a":{"b":1,"B":2}}`:                          "",
		`{"a":[[],{},{"b":[{"c":1,"c":2}]}]}`:          "a[2].b[0].c",
		`{` + strings.Join(many, ",") + `}`:            "",
		`{` + strings.Join(many, ",") + `,"kxx":0}`:    "kxx",
		`{` + strings.Join(many, ",\n") + `, "k" : 0}`: "k",
		`{"":1,"":2}`: "",
	} {
		err := CheckRepeatedKeys([]byte(text), nil)
		if text == `{"":1,"":2}` {
			if err == nil {
				t.Error("an empty key given twice passed")
			}
			continue
		}
		if (err == nil) != (want == "") || err != nil && !strings.Contains(err.Error(), "the key "+want+" is given twice") {
			t.Errorf("%.40s: %v, want %q", text, err, want)
		}
	}
}

// A name of a field is one in any case; a key of a map is what is written.
func TestCheckRepeatedKeys_KnowsWhatItIsDecodedInto(t *testing.T) {
	t.Parallel()
	type inner struct {
		DecidedBy string `json:"decided_by"`
		Fields    map[string]inner
	}
	type outer struct {
		Signoff *inner  `json:"signoff"`
		List    []inner `json:"list"`
	}
	for text, want := range map[string]string{
		`{"signoff":{"decided_by":"a","DECIDED_BY":"b"}}`:     "signoff.DECIDED_BY",
		`{"signoff":{"DECIDED_BY":"b","decided_by":"a"}}`:     "signoff.decided_by",
		`{"Signoff":{"decided_by":"a"}}`:                      "",
		`{"signoff":null,"SIGNOFF":{}}`:                       "SIGNOFF",
		`{"list":[{},{"fields":{"a":{},"A":{}}}]}`:            "",
		`{"list":[{"fields":{"a":{"fields":1,"Fields":2}}}]}`: "list[0].fields.a.Fields",
		`{"unknown":{"a":1,"A":2}}`:                           "",
	} {
		err := CheckRepeatedKeys([]byte(text), &outer{})
		if (err == nil) != (want == "") || err != nil && !strings.Contains(err.Error(), "the key "+want+" is given twice") {
			t.Errorf("%s: %v, want %q", text, err, want)
		}
	}
}

func TestWriteManifest_RefusesAnUnknownProfile(t *testing.T) {
	t.Parallel()
	path := put(t, t.TempDir(), "manifest.json", `{"parent":null}`)
	if err := WriteManifest(path, &DomainManifest{Profile: "atomz"}); err == nil || !strings.Contains(err.Error(), "unknown manifest profile") {
		t.Errorf("%v", err)
	}
	if text, err := os.ReadFile(path); err != nil || string(text) != `{"parent":null}` {
		t.Errorf("the file became %q (%v)", text, err)
	}
}
