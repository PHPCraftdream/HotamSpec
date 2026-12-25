package invariants

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// Every domain beside the self-hosting one is judged; a directory without a
// graph.json is not a domain.
func TestCheckDomainManifest_JudgesEverySiblingDomain(t *testing.T) {
	t.Parallel()
	const good = `{"purpose":"p","goals":["g"],"director":"d"}`
	manifests := map[string]string{
		"self":       good,
		"missing":    "",
		"broken":     `{"purpose":`,
		"no-purpose": `{"purpose":" ","goals":["g"],"director":"d"}`,
		"no-goals":   `{"purpose":"p","goals":[" "],"director":"d"}`,
		"headless":   `{"purpose":"p","goals":["g"]}`,
	}
	domains := filepath.Join(t.TempDir(), "domains")
	for name, manifest := range manifests {
		dir := filepath.Join(domains, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "graph.json"), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		if manifest == "" {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(manifest), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(domains, "not-a-domain"), 0o755); err != nil {
		t.Fatal(err)
	}
	g := &ontology.Graph{SelfHosting: true, DomainDir: filepath.Join(domains, "self")}
	for check, want := range map[string][]string{
		"check_domain_manifest_exists_and_importable": {"broken", "missing"},
		"check_domain_manifest_description_nonempty":  {"no-purpose"},
		"check_domain_manifest_goals_nonempty":        {"no-goals"},
		"check_domain_manifest_director_nonempty":     {"headless"},
		"check_domain_manifest_valid":                 {"broken", "missing", "no-purpose", "no-goals", "headless"},
	} {
		var got []string
		for _, v := range runCheck(t, check, g) {
			got = append(got, v.ID)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", check, got, want)
		}
	}
}

func TestCheckDomainManifest_NotJudgedOutsideDomains(t *testing.T) {
	t.Parallel()
	for _, dir := range []string{"", t.TempDir()} {
		if vs := runCheck(t, "check_domain_manifest_valid", &ontology.Graph{SelfHosting: true, DomainDir: dir}); len(vs) != 0 {
			t.Errorf("DomainDir %q: %v", dir, vs)
		}
	}
}

func TestCheckDomainDirectorExists_Noop(t *testing.T) {
	t.Parallel()
	g := &ontology.Graph{Stakeholders: []ontology.Stakeholder{sA}}
	if vs := runCheck(t, "check_domain_director_exists", g); len(vs) != 0 {
		t.Fatalf("check_domain_director_exists is an honest no-op; expected no violations, got %v", vs)
	}
}

func TestCheckAgentHasAgentsSubdir_Noop(t *testing.T) {
	t.Parallel()
	g := &ontology.Graph{Stakeholders: []ontology.Stakeholder{sA}}
	if vs := runCheck(t, "check_agent_has_agents_subdir", g); len(vs) != 0 {
		t.Fatalf("check_agent_has_agents_subdir is an honest no-op; expected no violations, got %v", vs)
	}
}

func TestCheckAgentHasDocsSubdir_Noop(t *testing.T) {
	t.Parallel()
	g := &ontology.Graph{Stakeholders: []ontology.Stakeholder{sA}}
	if vs := runCheck(t, "check_agent_has_docs_subdir", g); len(vs) != 0 {
		t.Fatalf("check_agent_has_docs_subdir is an honest no-op; expected no violations, got %v", vs)
	}
}

func TestCheckAgentHasToolsSubdir_Noop(t *testing.T) {
	t.Parallel()
	g := &ontology.Graph{Stakeholders: []ontology.Stakeholder{sA}}
	if vs := runCheck(t, "check_agent_has_tools_subdir", g); len(vs) != 0 {
		t.Fatalf("check_agent_has_tools_subdir is an honest no-op; expected no violations, got %v", vs)
	}
}
