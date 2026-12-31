package loader

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeValuesManifest(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestLoadManifest_UnknownEnumValueIsError(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"discipline", "claim_authority", "public_surface_authority",
		"scenario_authority", "atom_shape", "requirements_authority", "gen_profile"} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			dir := writeValuesManifest(t, `{"`+key+`": "tpyo"}`)
			_, err := LoadManifest(filepath.Join(dir, "manifest.json"))
			if err == nil || !strings.Contains(err.Error(), "unknown manifest "+key+` "tpyo"`) {
				t.Fatalf("LoadManifest = %v, want an unknown %s error", err, key)
			}
		})
	}
}

func TestLoadManifest_KnownAndEmptyEnumValuesLoad(t *testing.T) {
	t.Parallel()
	for _, body := range []string{
		`{"discipline": "", "gen_profile": "", "atom_shape": null}`,
		`{"claim_authority": "authored"}`,
		`{"discipline": "full", "claim_authority": "scenario", "public_surface_authority": "linked",
		  "scenario_authority": "quality", "atom_shape": "strict", "requirements_authority": "code", "gen_profile": "full"}`,
	} {
		dir := writeValuesManifest(t, body)
		if _, err := LoadManifest(filepath.Join(dir, "manifest.json")); err != nil {
			t.Errorf("LoadManifest(%s): %v", body, err)
		}
	}
}

func TestUnknownManifestKeys(t *testing.T) {
	t.Parallel()
	dir := writeValuesManifest(t, `{"disciplin": "full", "Purpose": "p", "parent": null, "_note": 1}`)
	if got, want := UnknownManifestKeys(dir), []string{"Purpose", "_note", "disciplin"}; !slices.Equal(got, want) {
		t.Fatalf("UnknownManifestKeys = %v, want %v", got, want)
	}
	if got := UnknownManifestKeys(t.TempDir()); got != nil {
		t.Fatalf("no manifest: %v, want nil", got)
	}
}
