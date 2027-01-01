package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"

	"github.com/PHPCraftdream/HotamSpec/internal/docbundle"
	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
)

// The machine marker is locale-independent. Only the comparative publication
// render uses it; calendar review classifiers still receive the current date.
var publicationDateRE = regexp.MustCompile(`<!-- hotam-publication-date: (\d{4}-\d{2}-\d{2}) -->`)

func publicationStampedDate(contents []byte) (string, bool) {
	match := publicationDateRE.FindSubmatch(contents)
	if len(match) != 2 {
		return "", false
	}
	date := string(match[1])
	_, err := time.Parse("2006-01-02", date)
	return date, err == nil
}

// domainGenerationDate uses the publication's own date, including localized
// boot views, so midnight never invalidates content-identical logical outputs.
func domainGenerationDate(domainDir string) (string, bool) {
	genDir := filepath.Join(domainDir, "docs", "gen")
	for _, name := range []string{"live-state", "AGENT-CONTEXT"} {
		// The main document first; a copy someone made of one has no say.
		paths, _ := fsio.Files(genDir, name+".", ".md")
		paths = slices.DeleteFunc(paths, func(path string) bool {
			language, localized := docbundle.LocalizedOutputLanguage(filepath.Base(path))
			return !localized || filepath.Base(path) != name+"."+language+".md"
		})
		for _, path := range append([]string{filepath.Join(genDir, name+".md")}, paths...) {
			if contents, err := os.ReadFile(path); err == nil {
				if date, ok := publicationStampedDate(contents); ok {
					return date, true
				}
			}
		}
	}
	if b, err := os.ReadFile(filepath.Join(genDir, "live-state.md")); err == nil {
		if date, ok := liveStateStampedDate(b); ok {
			return date, true
		}
	}
	return "", false
}
