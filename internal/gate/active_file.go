package gate

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
)

// BuildsHere reports whether go takes the file into a build here: by its name, its
// build tags and the tags, system and architecture the user set for go.
func BuildsHere(path string) (bool, error) {
	context := buildContext()
	here, err := context.MatchFile(filepath.Dir(path), filepath.Base(path))
	if err != nil || !here || context.CgoEnabled || !strings.HasSuffix(path, ".go") {
		return here, err
	}
	// Without cgo a file that needs C is left out as if it had the tag.
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
	if file == nil {
		return here, err
	}
	return !slices.ContainsFunc(file.Imports, func(imp *ast.ImportSpec) bool { return imp.Path.Value == `"C"` }), nil
}

func buildContext() build.Context {
	context := build.Default
	context.GOOS, context.GOARCH = goSetting("GOOS", runtime.GOOS), goSetting("GOARCH", runtime.GOARCH)
	if cgo := goSetting("CGO_ENABLED", ""); cgo != "" {
		context.CgoEnabled = cgo == "1"
	}
	// The last of equal flags counts, as for go itself.
	var tags []string
	modes := map[string]bool{}
	for _, word := range splitGoFlags(goSetting("GOFLAGS", "")) {
		name, value, given := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(word, "-"), "-"), "=")
		switch {
		case !strings.HasPrefix(word, "-"):
		case name == "tags":
			tags = strings.FieldsFunc(strings.Trim(value, `'"`), func(r rune) bool { return r == ',' || r == ' ' })
		case name == "race" || name == "msan" || name == "asan":
			on, err := strconv.ParseBool(value)
			modes[name] = !given || err == nil && on
		}
	}
	for _, mode := range []string{"race", "msan", "asan"} {
		if modes[mode] {
			tags = append(tags, mode) // go sets it for such a build
		}
	}
	context.BuildTags = tags
	return context
}

// splitGoFlags splits GOFLAGS as go does: by spaces, a word may stand in quotes.
func splitGoFlags(text string) []string {
	var words []string
	for text = strings.TrimSpace(text); text != ""; text = strings.TrimSpace(text) {
		end := strings.IndexFunc(text, unicode.IsSpace)
		if quote := text[0]; quote == '\'' || quote == '"' {
			if at := strings.IndexByte(text[1:], quote); at >= 0 {
				words, text = append(words, text[1:1+at]), text[at+2:]
				continue
			}
		}
		if end < 0 {
			end = len(text)
		}
		words, text = append(words, text[:end]), text[end:]
	}
	return words
}

// testRunsFrom fails when go would run test, but not the one in this file: it finds a
// test by its name in the whole package. A file that is not there, or does not hold
// the test, is the caller's to report.
func testRunsFrom(path, test string) error {
	root, _, _ := strings.Cut(test, "/")
	if root == "" {
		return nil
	}
	name := filepath.Base(path)
	if !strings.HasSuffix(name, "_test.go") {
		return fmt.Errorf("%s is no test file: go does not run %s from it", name, root)
	}
	if _, err := os.Stat(path); err != nil {
		return nil
	}
	if here, err := BuildsHere(path); err != nil || !here {
		return errors.Join(fmt.Errorf("%s is not built here: another system or a build tag", name), err)
	}
	holds := func(text []byte) bool { return bytes.Contains(text, []byte("\nfunc "+root+"(")) }
	own, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	others, err := fsio.Files(filepath.Dir(path), "", "_test.go")
	if err != nil {
		return err
	}
	for _, other := range others {
		if filepath.Base(other) == name {
			continue
		}
		text, err := os.ReadFile(other)
		if err != nil {
			return err
		}
		if !holds(text) {
			continue
		}
		if here, err := BuildsHere(other); err != nil || here {
			if err == nil && !holds(own) {
				return fmt.Errorf("%s is declared in %s, not in %s: correct the link", root, filepath.Base(other), name)
			}
			return errors.Join(fmt.Errorf("%s is declared in %s too, and a run tells nobody which of them it was: rename one", root, filepath.Base(other)), err)
		}
	}
	return nil
}

// goSetting is a setting as `go env` gives it: the environment, then the user's file.
func goSetting(name, otherwise string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	for line := range strings.Lines(string(userGoConfig())) {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), name+"="); ok && value != "" {
			return value
		}
	}
	return otherwise
}
