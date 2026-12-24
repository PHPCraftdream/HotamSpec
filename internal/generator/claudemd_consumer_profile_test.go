package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRenderBusinessContent_FullProfileSectionOrderUnchanged is the
// regression guard for the FULL profile: the BUSINESS-bucket order must
// stay byte-identical to the pre-reorder sequence
// (LIVE-STATE → DOMAIN-MAP → PARENT-PROJECT → CONSTITUTION → AGENT-MAP →
// CONCEPT-MAP → RECENTLY-REJECTED), with PROJECT-ESSENCE and
// STAKEHOLDERS NOT present. The engine's own self-hosting domains keep
// the operational order; only consumer domains get the essence-first UX.
func TestRenderBusinessContent_FullProfileSectionOrderUnchanged(t *testing.T) {
	t.Parallel()
	g := loadFixtureGraph(t)
	repoRoot := t.TempDir()
	out := RenderBusinessContent(g, "hotam-spec-self", repoRoot, 4200, nil, "2026-07-12", false)

	wantOrder := []string{
		"LIVE-STATE", "DOMAIN-MAP", "PARENT-PROJECT", "CONSTITUTION",
		"AGENT-MAP", "CONCEPT-MAP", "RECENTLY-REJECTED",
	}
	lastPos := -1
	for _, name := range wantOrder {
		begin := BeginSentinel(name)
		pos := strings.Index(out, begin)
		if pos == -1 {
			t.Fatalf("full BUSINESS bucket missing BEGIN sentinel for %s", name)
		}
		if pos < lastPos {
			t.Errorf("full BUSINESS bucket order drifted: %s BEGIN (pos %d) must come AFTER the previous block (pos %d)", name, pos, lastPos)
		}
		lastPos = pos
	}
	// consumer-only blocks must NOT appear under the full profile
	for _, name := range []string{"PROJECT-ESSENCE", "STAKEHOLDERS"} {
		if strings.Contains(out, BeginSentinel(name)) {
			t.Errorf("full BUSINESS bucket must not carry consumer-only block %s", name)
		}
	}
}

// TestConsumerHeaderLine_PurposePresent proves the GREEN path: a manifest
// carrying a purpose renders "# <domainName> — <purpose>", the domain-first
// header external review P1 (task E2) requires — the file's first line
// must name the DOMAIN, not "Hotam-Spec framework".
func TestConsumerHeaderLine_PurposePresent(t *testing.T) {
	t.Parallel()
	repoRoot := t.TempDir()
	domainDir := filepath.Join(repoRoot, "domains", "acme-widgets")
	if err := os.MkdirAll(domainDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	manifest := `{"purpose": "Ships widgets to acme customers."}`
	if err := os.WriteFile(filepath.Join(domainDir, "manifest.json"), []byte(manifest), 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	got := consumerHeaderLine(repoRoot, "acme-widgets")
	want := "# acme-widgets — Ships widgets to acme customers."
	if got != want {
		t.Errorf("consumerHeaderLine = %q, want %q", got, want)
	}
}

// TestConsumerHeaderLine_MissingManifestFallsBackToBareDomainName proves the
// degrade path: no manifest / no purpose still yields an honest, non-empty
// header — just the domain name, no dangling em-dash.
func TestConsumerHeaderLine_MissingManifestFallsBackToBareDomainName(t *testing.T) {
	t.Parallel()
	repoRoot := t.TempDir()
	got := consumerHeaderLine(repoRoot, "never-existed")
	want := "# never-existed"
	if got != want {
		t.Errorf("consumerHeaderLine = %q, want %q", got, want)
	}
}

// TestRenderClaudeMDFromTemplate_FullProfileHeaderUnchanged is the
// regression guard for the FULL profile: the framework-identity header and
// MIND-before-BUSINESS ordering must stay exactly as before task E2 — only
// the consumer profile reorders.
func TestRenderClaudeMDFromTemplate_FullProfileHeaderUnchanged(t *testing.T) {
	t.Parallel()
	g := loadFixtureGraph(t)
	repoRoot := t.TempDir()
	out := RenderClaudeMDFromTemplate(g, "hotam-spec-self", repoRoot, 4200, nil, "2026-07-12", false)

	firstLine := strings.SplitN(out, "\n", 2)[0]
	if firstLine != "# CLAUDE.md — Hotam-Spec framework" {
		t.Errorf("full-profile crystal first line = %q, want the framework-identity header", firstLine)
	}
	roleAt := strings.Index(out, BeginSentinel("OPERATOR-ROLE"))
	liveStateAt := strings.Index(out, BeginSentinel("LIVE-STATE"))
	if roleAt == -1 || liveStateAt == -1 {
		t.Fatalf("full-profile crystal missing OPERATOR-ROLE or LIVE-STATE sentinel")
	}
	if roleAt > liveStateAt {
		t.Errorf("full-profile crystal must keep MIND (OPERATOR-ROLE, pos %d) BEFORE BUSINESS (LIVE-STATE, pos %d)", roleAt, liveStateAt)
	}
}
