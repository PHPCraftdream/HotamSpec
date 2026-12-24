package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// engineLineEndings pins LF for the files the engine writes and compares.
var engineLineEndings = []string{
	"graph.json text eol=lf",
	"graph.lock text eol=lf",
	"manifest.json text eol=lf",
	"CLAUDE.md text eol=lf",
	"CLAUDE.*.md text eol=lf",
	"AGENTS.md text eol=lf",
	"GEMINI.md text eol=lf",
	"**/docs/gen/** text=auto eol=lf",
	"**/framework/**/*.md text eol=lf",
	"**/spec/hotamspec/*.go text eol=lf",
	"**/spec/hotamontology/*.go text eol=lf",
	"**/spec/registrydump/*.go text eol=lf",
}

// ensureGitattributes creates <dir>/.gitattributes and returns its path. An
// existing file is left alone: the missing lines are reported instead.
func ensureGitattributes(dir string) (string, error) {
	path := filepath.Join(dir, ".gitattributes")
	existing, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		text := "# Hotam-Spec writes these files with LF; keep them so under core.autocrlf.\n" +
			strings.Join(engineLineEndings, "\n") + "\n"
		return path, writeFileMkdir(path, []byte(text))
	}
	if err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	have := map[string]bool{}
	for _, line := range strings.Split(string(existing), "\n") {
		have[strings.Join(strings.Fields(line), " ")] = true
	}
	var missing []string
	for _, line := range engineLineEndings {
		if !have[line] {
			missing = append(missing, line)
		}
	}
	if len(missing) > 0 {
		fmt.Fprintf(os.Stderr, "note: %s already exists; left unchanged. Add these lines to it:\n%s\n", path, strings.Join(missing, "\n"))
	}
	return "", nil
}
