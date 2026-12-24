package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGitattributesIsCreatedOnceAndNeverOverwritten(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path, err := ensureGitattributes(dir)
	if err != nil || path != filepath.Join(dir, ".gitattributes") {
		t.Fatalf("path %q, err %v", path, err)
	}
	own := []byte("*.png binary\n")
	if err := os.WriteFile(path, own, 0o644); err != nil {
		t.Fatal(err)
	}
	if written, err := ensureGitattributes(dir); err != nil || written != "" {
		t.Fatalf("written %q, err %v", written, err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != string(own) {
		t.Fatalf("existing file changed: %q, err %v", got, err)
	}
}

func TestInitWritesGitattributes(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "d")
	if err := cmdInit([]string{dir}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".gitattributes")); err != nil {
		t.Fatal(err)
	}
}
