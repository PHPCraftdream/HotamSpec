package loader

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
)

// validateManifestValues refuses an unknown value of an enumerated field: read
// as absent, a typo would silently switch a strict mode off. "" is absent.
func validateManifestValues(m *DomainManifest) error {
	check := func(key, value string, known ...string) error {
		if value == "" || slices.Contains(known, value) {
			return nil
		}
		return fmt.Errorf("unknown manifest %s %q (known values: %s)", key, value, strings.Join(known, ", "))
	}
	if _, known := manifestProfiles[m.Profile]; m.Profile != "" && !known {
		return fmt.Errorf("unknown manifest profile %q (known profiles: %s)", m.Profile, knownProfileNames())
	}
	for _, d := range oneWayDoors {
		known := []string{d.value}
		if d.key == claimAuthorityDoor.key {
			known = append(known, claimAuthorityAuthored)
		}
		if err := check(d.key, d.declared(m), known...); err != nil {
			return err
		}
	}
	if err := check("requirements_authority", m.RequirementsAuthority, RequirementsAuthorityCode); err != nil {
		return err
	}
	return check("gen_profile", m.GenProfile, GenProfileFull, GenProfileConsumer)
}

// claimAuthorityAuthored spells out claim_authority's default.
const claimAuthorityAuthored = "authored"

// UnknownManifestKeys lists the top-level keys of the domain's manifest.json
// that no field reads; nil when the file is absent or not a JSON object.
func UnknownManifestKeys(domainDir string) []string {
	data, err := os.ReadFile(ManifestPath(filepath.Join(domainDir, "graph.json")))
	if err != nil {
		return nil
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(data, &fields) != nil {
		return nil
	}
	known := manifestKeys()
	var unknown []string
	for key := range fields {
		if !slices.Contains(known, key) {
			unknown = append(unknown, key)
		}
	}
	sort.Strings(unknown)
	return unknown
}

// manifestKeys are the names of the fields a manifest may have.
func manifestKeys() []string {
	var known []string
	t := reflect.TypeFor[DomainManifest]()
	for i := range t.NumField() {
		if name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ","); name != "" {
			known = append(known, name)
		}
	}
	return known
}
