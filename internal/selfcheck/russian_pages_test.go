package selfcheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	cyrillic  = regexp.MustCompile(`\p{Cyrillic}`)
	narration = regexp.MustCompile(`^(\*\*Сценарий:\*\*|- (Дано:|Когда|Тогда)) `)
)

// The Russian pages of the self specification read in Russian: every heading,
// every claim and every step of a scenario.
func TestRussianPagesReadInRussian(t *testing.T) {
	pages, err := filepath.Glob("../../domains/hotam-spec-self/docs/gen/spec/ru/topic/*.md")
	if err != nil || len(pages) == 0 {
		t.Fatalf("no Russian topic pages: %v", err)
	}
	for _, page := range pages {
		data, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			line = strings.TrimSpace(line)
			text := ""
			switch {
			case strings.HasPrefix(line, "### `R-"): // the id is the heading, the claim follows
				if i+2 < len(lines) {
					text = lines[i+2]
				}
			case strings.HasPrefix(line, "### "):
				text = line
			case narration.MatchString(line):
				text = narration.ReplaceAllString(line, "")
			}
			if text != "" && !cyrillic.MatchString(text) {
				t.Errorf("%s:%d is not in Russian: %s", filepath.Base(page), i+1, line)
			}
		}
	}
}
