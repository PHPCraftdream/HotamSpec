package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestFirstWholeSentence_KeepsMeaning(t *testing.T) {
	t.Parallel()
	whole := []string{
		"Штраф, руб. в день — 100.",
		"Ставка НДС, см. Приложение 2, равна 20.",
		"Адрес: г. Москва, ул. Ленина.",
		"Сумма т.е. НДС включён.",
		"The fee, e.g. Friday pickup, is 5.",
		"Ask Mr. Smith first.",
		"Limit is 10 approx. Monday.",
		"Pay within 5 days. 3 more are tolerated.",
	}
	for _, text := range whole {
		if got := firstWholeSentence(text); got != text {
			t.Errorf("firstWholeSentence(%q) = %q, want the whole text", text, got)
		}
	}
	for text, want := range map[string]string{
		"Штраф — 100. Оплата за день.":                    "Штраф — 100.",
		"Parcels ship daily (always). `Express` differs.": "Parcels ship daily (always).",
		"A line ends.\nanother starts":                    "A line ends.",
		"罚款每天 100 元。逾期另计。":                                "罚款每天 100 元。",
	} {
		if got := firstWholeSentence(text); got != want {
			t.Errorf("firstWholeSentence(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestConsumerCrystal_CapsNotEnforcedList(t *testing.T) {
	t.Parallel()
	g := consumerTestGraph(90, strings.Repeat(" long claim padding words", 8))
	out := renderConsumerForTest(t, g)
	if !strings.Contains(out, "more (`hotam req list --domain domains/acme`).") {
		t.Errorf("long not-ENFORCED list is not capped:\n%s", out)
	}
	if strings.Contains(out, "R-item-088[") {
		t.Errorf("ids beyond the cap are still listed:\n%s", out)
	}
}

func TestAgentContextNamesTheCopyNotTheLiveGraphAsArchive(t *testing.T) {
	t.Parallel()
	text := strings.Join(renderAgentContextDocsGenIndex(&ontology.Graph{}, "acme", false), "\n")
	if !strings.Contains(text, "- `domains/acme/docs/gen/graph.json`") || strings.Contains(text, "- `domains/acme/graph.json`") {
		t.Errorf("the archival entry must be the generated copy:\n%s", text)
	}
	if strings.Contains(text, "MANDATORY") {
		t.Errorf("index demands per-session reading that the digest calls on demand:\n%s", text)
	}
}

func TestLocalizedPipelineKeepsGateStageOrder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(`{"gate_stage_order":["draft","signed"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	g := &ontology.Graph{
		DomainDir: dir, Languages: []string{"en", "ru"}, DefaultLanguage: "en",
		Processes: []ontology.Process{{ID: "P-main", Steps: []ontology.Step{{Name: "draft"}}}},
	}
	docs, err := BuildLocalizedDocumentsWithViolations(g, "acme", t.TempDir(), "2026-10-01", nil)
	if err != nil {
		t.Fatal(err)
	}
	pipelines := 0
	for path, content := range docs {
		if !strings.Contains(path, "PIPELINE") {
			continue
		}
		pipelines++
		draft, signed := strings.Index(content, "**draft**"), strings.Index(content, "**signed**")
		if draft < 0 || signed < draft {
			t.Errorf("%s lost the stage order:\n%s", path, content)
		}
	}
	if pipelines != 2 {
		t.Fatalf("got %d PIPELINE views, want 2", pipelines)
	}
}
