package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// testPlan is what to run: packages run whole, and packages run for some of
// their tests (a package with none selected is still compiled).
type testPlan struct {
	whole    []string            // ./ package patterns
	narrowed map[string][]string // ./ package pattern -> test names
	counts   map[string]int      // ./ package pattern -> tests it declares
}

func (p testPlan) print(w io.Writer) {
	for _, pattern := range p.whole {
		fmt.Fprintf(w, "  %s  (every test)\n", pattern)
	}
	for _, pattern := range sortedKeys(p.narrowed) {
		names := p.narrowed[pattern]
		fmt.Fprintf(w, "  %s  %d of %d test(s)", pattern, len(names), p.counts[pattern])
		if len(names) == 0 {
			fmt.Fprint(w, " — compiled only")
		}
		fmt.Fprintln(w)
	}
}

// everyTest runs whole each package of the plan: more tests, never fewer packages.
func (p testPlan) everyTest() testPlan {
	whole := append(append([]string{}, p.whole...), sortedKeys(p.narrowed)...)
	sort.Strings(whole)
	return testPlan{whole: whole}
}

// commands are the `go test` argument lists: one for the whole packages, one
// for the narrowed ones. -run is one pattern for every narrowed package, so a
// test that shares a selected test's name in another narrowed package runs
// too: more, never less. A pattern too long for a command line is given for each
// package by itself, and a package whose own is too long runs whole.
func (p testPlan) commands(short bool) [][]string {
	base := []string{"test", "-timeout", "30m"}
	if short {
		base = append(base, "-short")
	}
	var out [][]string
	if len(p.whole) > 0 {
		out = append(out, append(append([]string{}, base...), p.whole...))
	}
	if len(p.narrowed) == 0 {
		return out
	}
	packages := sortedKeys(p.narrowed)
	var names []string
	for _, list := range p.narrowed {
		names = append(names, list...)
	}
	if run := runPattern(names); len(run) <= maxRunPattern {
		return append(out, append(append(append([]string{}, base...), "-run", run), packages...))
	}
	for _, pkg := range packages {
		args := append([]string{}, base...)
		if run := runPattern(p.narrowed[pkg]); len(run) <= maxRunPattern {
			args = append(args, "-run", run)
		}
		out = append(out, append(args, pkg))
	}
	return out
}

// maxRunPattern leaves room for the packages on a command line, which Windows ends at
// 32767 characters.
const maxRunPattern = 20000

func runPattern(names []string) string {
	if len(names) == 0 {
		return "^$"
	}
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = regexp.QuoteMeta(name)
	}
	sort.Strings(quoted)
	return "^(" + strings.Join(dedupe(quoted), "|") + ")$"
}

// narrow keeps, in each selected package, the tests that reach the change,
// and adds a package outside the selection whose tests name a changed file.
func narrow(pkgs []pkg, root, base string, changed, selected []string) (testPlan, error) {
	files, pkgNames, dirs, counts := moduleFiles(pkgs)
	idx := buildIndex(files, pkgNames)
	for _, n := range idx.nodes {
		if n.entry && n.key.name != "TestMain" {
			counts[n.key.pkg]++
		}
	}
	isGoSource := func(file string) bool {
		if !strings.HasSuffix(file, ".go") {
			return false
		}
		for _, part := range strings.Split(file, "/") {
			if part == "testdata" {
				return false
			}
		}
		return dirs[path.Dir(file)]
	}
	pkgOf := func(file string) string {
		if dir := path.Dir(file); dir != "" {
			return dir
		}
		return "."
	}
	changes, err := describeChanges(root, base, changed, isGoSource)
	if err != nil {
		return testPlan{}, err
	}
	sel := selectTests(idx, changes, isGoSource, pkgOf, pkgNames)
	runUnlinkedWhole(idx, pkgs, changed, sel)
	return planFrom(sel, selected, counts, len(changed) > 0), nil
}

// runUnlinkedWhole runs a whole package that reads a changed non-Go file when
// no test of it can be tied to that file.
func runUnlinkedWhole(idx *moduleIndex, pkgs []pkg, changed []string, sel selection) {
	byRel := map[string]pkg{}
	for _, p := range pkgs {
		rel := strings.TrimPrefix(strings.TrimPrefix(p.ImportPath, modulePath), "/")
		if rel == "" {
			rel = "."
		}
		byRel[rel] = p
	}
	for _, file := range changed {
		if strings.HasSuffix(file, ".go") || isBuildDefinition(file) {
			continue
		}
		linked := establishedPackages(idx, file)
		for _, reader := range dataReaders(byRel, file) {
			if !linked[reader] {
				sel.whole[reader] = true
			}
		}
	}
}

// planFrom is the pure end of narrow.
func planFrom(sel selection, selected []string, counts map[string]int, anyChange bool) testPlan {
	plan := testPlan{narrowed: map[string][]string{}, counts: map[string]int{}}
	whole := map[string]bool{}
	chosen := map[string]bool{}
	for _, pattern := range selected {
		chosen[strings.TrimPrefix(pattern, "./")] = true
	}
	for pkg := range sel.tests {
		chosen[pkg] = true
	}
	for pkg := range sel.whole {
		chosen[pkg] = true
		whole[pkg] = true
	}
	if anyChange {
		for _, reader := range treeReaders {
			if _, known := counts[reader]; known {
				chosen[reader] = true
				whole[reader] = true
			}
		}
	}
	for pkg := range chosen {
		pattern := "./" + pkg
		if pkg == "." {
			pattern = "./"
		}
		if whole[pkg] {
			plan.whole = append(plan.whole, pattern)
			continue
		}
		plan.narrowed[pattern] = append([]string{}, sel.tests[pkg]...)
		plan.counts[pattern] = counts[pkg]
	}
	sort.Strings(plan.whole)
	return plan
}

// moduleFiles reads every Go file of every listed package.
func moduleFiles(pkgs []pkg) ([]goFile, map[string]string, map[string]bool, map[string]int) {
	var files []goFile
	names := map[string]string{}
	dirs := map[string]bool{}
	counts := map[string]int{}
	for _, p := range pkgs {
		rel := strings.TrimPrefix(strings.TrimPrefix(p.ImportPath, modulePath), "/")
		if rel == "" {
			rel = "."
		}
		names[rel] = p.Name
		dirs[rel] = true
		counts[rel] = 0
		for _, group := range []struct {
			list []string
			test bool
		}{{p.GoFiles, false}, {p.TestGoFiles, true}, {p.XTestGoFiles, true}} {
			for _, name := range group.list {
				full := filepath.Join(p.Dir, name)
				text, err := os.ReadFile(full)
				if err != nil {
					continue
				}
				file := path.Join(rel, name)
				if rel == "." {
					file = name
				}
				f := goFile{pkg: rel, file: file, testFile: group.test, text: text}
				files = append(files, f)
			}
		}
	}
	return files, names, dirs, counts
}

// describeChanges reads, for each changed Go source, its diff against the
// merge base and the base version; a data file needs only its name.
func describeChanges(root, base string, changed []string, isGoSource func(string) bool) ([]fileChange, error) {
	mergeBase, err := git(root, "merge-base", base, "HEAD")
	if err != nil {
		return nil, err
	}
	mergeBase = strings.TrimSpace(mergeBase)
	untrackedOut, err := git(root, "ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	untracked := map[string]bool{}
	for _, f := range fileNames(untrackedOut) {
		untracked[f] = true
	}
	var out []fileChange
	for _, file := range changed {
		change := fileChange{file: file}
		if !isGoSource(file) {
			out = append(out, change)
			continue
		}
		if untracked[file] {
			change.whole = true
			out = append(out, change)
			continue
		}
		if text, err := git(root, "show", mergeBase+":"+file); err == nil {
			change.baseText = []byte(text)
		}
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(file))); err != nil || change.baseText == nil {
			change.whole = true
			out = append(out, change)
			continue
		}
		diff, err := git(root, "diff", "-U0", "--no-color", "--no-ext-diff", mergeBase, "--", file)
		if err != nil {
			return nil, err
		}
		change.current, change.base = parseHunks(diff)
		out = append(out, change)
	}
	return out, nil
}

func git(root string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return string(out), nil
}

func sortedKeys(m map[string][]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
