package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// A method doc authored with `>>>>> lang=` blocks carries every language. A
// per-language MODELS view must show the block of ITS language, not all of them
// flattened into one table cell.
func TestModelDocShowsOnlyTheBlockOfTheViewLanguage(t *testing.T) {
	doc := ">>>>> lang=ru\nПравило срабатывает при превышении порога\nnot: Правило не срабатывает\n\n>>>>> lang=en\nThe rule fires above the threshold\nnot: The rule does not fire\n\n>>>>> lang=zh\n规则在超过阈值时触发"
	g := &ontology.Graph{Languages: []string{"ru", "en", "zh"}, DefaultLanguage: "ru"}

	g.RenderLanguage = "en"
	got := modelDoc(g, doc)
	if !strings.Contains(got, "fires above the threshold") || strings.Contains(got, "Правило") || strings.Contains(got, "规则") || strings.Contains(got, ">>>>>") {
		t.Errorf("en view must show only the en block, got %q", got)
	}
	g.RenderLanguage = "zh"
	if got := modelDoc(g, doc); !strings.Contains(got, "规则") || strings.Contains(got, "fires") || strings.Contains(got, ">>>>>") {
		t.Errorf("zh view must show only the zh block, got %q", got)
	}
	g.RenderLanguage = "ru"
	if got := modelDoc(g, doc); !strings.Contains(got, "Правило срабатывает") || strings.Contains(got, "fires") {
		t.Errorf("ru view must show only the ru block, got %q", got)
	}
	// A doc with no markers is returned unchanged; so is any doc for a one-language domain.
	if got := modelDoc(g, "Plain doc."); got != "Plain doc." {
		t.Errorf("unmarked doc must be unchanged, got %q", got)
	}
	// A verbatim block applies to every language.
	if got := modelDoc(g, ">>>>> lang=*\n42"); got != "42" {
		t.Errorf("verbatim block must be shown as is, got %q", got)
	}
}

// The same through the real page: the scan must not lose the block borders.
func TestModelsPageShowsDocsOfItsLanguage(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for path, content := range map[string]string{
		"spec/go.mod": "module shop-spec\n\ngo 1.25\n",
		"spec/model/order.go": "package model\n\n// >>>>> lang=en\n// Order is a basket.\n//\n// >>>>> lang=ru\n// Order — корзина.\ntype Order struct{ Cents int }\n\n" +
			"// >>>>> lang=en\n// The total is paid\n//\n// >>>>> lang=ru\n// Сумма оплачена\nfunc (o Order) Paid() bool { return o.Cents == 0 }\n",
	} {
		full := filepath.Join(dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for language, want := range map[string][2]string{
		"en": {"Order is a basket.", "The total is paid"},
		"ru": {"Order — корзина.", "Сумма оплачена"},
	} {
		g := &ontology.Graph{DomainDir: dir, Languages: []string{"en", "ru"}, DefaultLanguage: "en", RenderLanguage: language,
			Requirements: []ontology.Requirement{{ID: "R-order-paid", ImplementedBy: []string{"spec/model/order.go:Order.Paid"}}}}
		page := BuildModels(g)
		for _, text := range want {
			if !strings.Contains(page, text) {
				t.Errorf("%s page lacks %q:\n%s", language, text, page)
			}
		}
		if strings.Contains(page, ">>>>>") {
			t.Errorf("%s page shows a language marker:\n%s", language, page)
		}
	}
}
