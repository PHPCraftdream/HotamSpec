package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The README's command table names every real command.
func TestReadmeNamesEveryCommand(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range commands {
		if !strings.Contains(string(readme), "`hotam "+c.name+"`") {
			t.Errorf("README.md does not name `hotam %s`", c.name)
		}
	}
}
