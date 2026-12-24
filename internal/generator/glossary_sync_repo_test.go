package generator

import (
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// codeTokens returns a source file's tokens without comments, which cite plan
// sections rather than glossary anchors.
func codeTokens(src []byte) string {
	fset := token.NewFileSet()
	var s scanner.Scanner
	s.Init(fset.AddFile("", fset.Base(), len(src)), src, nil, 0)
	var b strings.Builder
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			return b.String()
		}
		b.WriteString(lit)
		b.WriteByte(' ')
	}
}

// TestGlossarySync_RealRepository audits the shipped glossary against the
// engine's own source (R-glossary-sync-fails-dead, -unused). The glossary
// itself and its translations do not count as use.
func TestGlossarySync_RealRepository(t *testing.T) {
	t.Parallel()
	var corpus []string
	for _, root := range []string{"../../cmd", "../../internal"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			name := d.Name()
			if d.IsDir() {
				if name == "testdata" || name == "localization" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == "glossary_terms_data.go" {
				return nil
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			corpus = append(corpus, codeTokens(src))
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	report := AuditGlossarySync(glossaryTerms, corpus)
	if len(report.DeadTerms) > 0 {
		t.Errorf("glossary terms used nowhere: %q", report.DeadTerms)
	}
	if len(report.UndefinedRefs) > 0 {
		t.Errorf("§-anchors missing from the glossary: %q", report.UndefinedRefs)
	}
}
