package generator

import (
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
