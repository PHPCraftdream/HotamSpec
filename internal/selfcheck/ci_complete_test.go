package selfcheck

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func readRepoFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

// What one CI job leaves to another is run by that other: a job removed with its part
// still left out of the rest would take the tests with it.
func TestEveryPartOfTheTestsHasItsJob(t *testing.T) {
	t.Parallel()
	makefile, workflow := readRepoFile(t, "Makefile"), readRepoFile(t, ".github/workflows/ci.yml")
	target := func(name string) string {
		_, rest, ok := strings.Cut(makefile, "\n"+name+":\n")
		if !ok {
			t.Fatalf("no target %s", name)
		}
		body, _, _ := strings.Cut(rest, "\n\n")
		return body
	}
	runs := func(name string) bool {
		return regexp.MustCompile(`(?m)^\s*run: make ` + name + `$`).MatchString(workflow)
	}
	inner := target("test-cmd-inner")
	left := regexp.MustCompile(`\$\((CMD_[A-Z]+)\)`).FindAllStringSubmatch(inner[strings.Index(inner, "-skip"):], -1)
	left = append(left, regexp.MustCompile(`\$\((CMD_[A-Z]+)\)`).FindAllStringSubmatch(target("test-cmd-external")[strings.Index(target("test-cmd-external"), "-skip"):], -1)...)
	parts := 0
	for _, part := range left {
		if part[1] == "CMD_PKGS" {
			continue
		}
		parts++
		name := "test-cmd-" + strings.ToLower(strings.TrimPrefix(part[1], "CMD_"))
		if !strings.Contains(target(name), "-run '$("+part[1]+")'") || !runs(name) {
			t.Errorf("$(%s) is left to %s, which does not run it or has no job", part[1], name)
		}
	}
	if parts < 4 {
		t.Errorf("only %d parts found: the reading is broken", parts)
	}
	for _, name := range []string{"test-cmd-inner", "test-other", "test-race-scoped"} {
		if !runs(name) {
			t.Errorf("no job runs %s", name)
		}
	}
	matrix := regexp.MustCompile(`part: \[([^\]]*)\]`).FindStringSubmatch(workflow)
	picks := regexp.MustCompile(`(?m)^RACE_PICK_(\w+) = (\S+)$`).FindAllStringSubmatch(makefile, -1)
	if matrix == nil || len(picks) != 2 {
		t.Fatalf("matrix %v, picks %v", matrix, picks)
	}
	for _, pick := range picks {
		if !regexp.MustCompile(`\b` + pick[1] + `\b`).MatchString(matrix[1]) {
			t.Errorf("the race tests of part %q have no machine: %s", pick[1], matrix[0])
		}
	}
	list := func(name string) []string {
		return strings.Fields(regexp.MustCompile(`(?m)^` + name + ` = (.*)$`).FindStringSubmatch(makefile)[1])
	}
	if parts := raceParts(list("RACE_PKGS"), list("RACE_HEAVY"), picks[0][2], picks[1][2]); parts != "" {
		t.Error(parts)
	}
	// Both machines get their own part, and the recipe picks by it.
	_, job, _ := strings.Cut(workflow, "\n  test-race:\n")
	if end := regexp.MustCompile(`\n\n  \S`).FindStringIndex(job); end != nil {
		job = job[:end[0]]
	}
	if !regexp.MustCompile(`(?m)^    env:\n      RACE_PART: \$\{\{ matrix\.part \}\}$`).MatchString(job) || !strings.Contains(job, "run: make test-race-scoped\n") || strings.Count(job, "RACE_PART") != 1 {
		t.Errorf("the race job does not hand its part to make:\n%s", job)
	}
	const pick = "$(if $(RACE_PART),$(call $(RACE_PICK_$(RACE_PART)),$(RACE_HEAVY),$(RACE_PKGS)),$(RACE_PKGS))"
	if recipe := strings.TrimSpace(target("test-race-scoped")); !strings.HasPrefix(recipe, "go test -race ") || !strings.HasSuffix(recipe, " "+pick) {
		t.Errorf("test-race-scoped does not run the part it is asked for: %s", recipe)
	}
	if !strings.Contains(target("test-other"), "all=$$(go list ./...) && taken=$$(go list ") {
		t.Error("test-other must stop when go cannot list the packages")
	}
}

// raceParts reads the two picks as make does and says what is wrong with the parts.
func raceParts(all, heavy []string, picks ...string) string {
	taken := map[string]int{}
	for _, pick := range picks {
		size := 0
		for _, pkg := range all {
			if named := slices.Contains(heavy, pkg); pick == "filter" && named || pick == "filter-out" && !named {
				taken[pkg]++
				size++
			}
		}
		if size == 0 {
			return pick + " takes no package"
		}
	}
	for _, pkg := range all {
		if taken[pkg] != 1 {
			return fmt.Sprintf("%s is in %d parts", pkg, taken[pkg])
		}
	}
	return ""
}

func TestRaceParts(t *testing.T) {
	t.Parallel()
	all := []string{"a", "b", "c"}
	for name, c := range map[string]struct {
		heavy, picks []string
		fine         bool
	}{
		"split": {[]string{"a"}, []string{"filter", "filter-out"}, true}, "one part twice": {[]string{"a"}, []string{"filter", "filter"}, false},
		"the rest twice": {[]string{"a"}, []string{"filter-out", "filter-out"}, false}, "an unknown name": {[]string{"x"}, []string{"filter", "filter-out"}, false},
	} {
		if got := raceParts(all, c.heavy, c.picks...); (got == "") != c.fine {
			t.Errorf("%s: %q", name, got)
		}
	}
}

// systemOf is the GOOS of the job that text ends in.
func systemOf(text string) string {
	runs := regexp.MustCompile(`runs-on: (\w+)`).FindAllStringSubmatch(text, -1)
	if len(runs) == 0 {
		return ""
	}
	return map[string]string{"windows": "windows", "macos": "darwin", "ubuntu": "linux"}[runs[len(runs)-1][1]]
}

// go test is content with a -run that matches nothing: a renamed test would leave
// Windows and macOS without it.
func TestEveryNamedTestOfTheWorkflowExists(t *testing.T) {
	t.Parallel()
	command := regexp.MustCompile(`go test [^\n]*-run ["']([^"']+)["'] \./(\S+)`)
	seen := 0
	for _, workflow := range []string{"ci.yml", "large-spec.yml"} {
		text := readRepoFile(t, ".github/workflows/"+workflow)
		for _, at := range command.FindAllStringSubmatchIndex(text, -1) {
			seen++
			found := []string{text[at[0]:at[1]], text[at[2]:at[3]], text[at[4]:at[5]]}
			system := systemOf(text[:at[0]])
			if system == "" {
				t.Fatalf("%s: which system runs %q?", workflow, found[0])
			}
			names := testNamesIn(t, found[2], system)
			for _, pattern := range alternatives(found[1]) {
				if !regexp.MustCompile(pattern).MatchString(names) {
					t.Errorf("%s: no test of %s matches %s", workflow, found[2], pattern)
				}
			}
		}
	}
	if seen < 4 {
		t.Errorf("%d commands found: the reading is broken", seen)
	}
}

// alternatives gives a pattern ^A_(B|C) as (?m)^A_B and (?m)^A_C.
func alternatives(pattern string) []string {
	parts := regexp.MustCompile(`^(.*)\(([^()]*)\)(.*)$`).FindStringSubmatch(pattern)
	if parts == nil {
		return []string{"(?m)" + pattern}
	}
	var out []string
	for _, choice := range strings.Split(parts[2], "|") {
		out = append(out, "(?m)"+parts[1]+choice+parts[3])
	}
	return out
}

// testNamesIn are the tests of pkg that go builds on system.
func testNamesIn(t *testing.T, pkg, system string) string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(repoRoot(t), filepath.FromSlash(pkg), "*_test.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no tests in %s: %v", pkg, err)
	}
	context := build.Default
	context.GOOS, context.GOARCH = system, map[string]string{"darwin": "arm64"}[system]
	if context.GOARCH == "" {
		context.GOARCH = "amd64"
	}
	var names []string
	for _, file := range files {
		if built, err := context.MatchFile(filepath.Dir(file), filepath.Base(file)); err != nil {
			t.Fatal(err)
		} else if !built {
			continue
		}
		// Declarations, not text: a fixture in a string declares tests too.
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range parsed.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test") {
				names = append(names, fn.Name.Name)
			}
		}
	}
	return strings.Join(names, "\n")
}

// The measurement runs for a change in anything it measures.
func TestLargeSpecRunsForWhatItMeasures(t *testing.T) {
	t.Parallel()
	_, rest, _ := strings.Cut(readRepoFile(t, ".github/workflows/large-spec.yml"), "    paths:\n")
	list, _, _ := strings.Cut(rest, "\n\n")
	var patterns []string
	for _, line := range strings.Split(list, "\n") {
		patterns = append(patterns, strings.Trim(strings.TrimPrefix(strings.TrimSpace(line), "- "), "'"))
	}
	// As GitHub reads them: the last pattern that matches decides, ** crosses
	// directories and * does not.
	starts := func(path string) bool {
		run := false
		for _, pattern := range patterns {
			glob, not := strings.CutPrefix(pattern, "!")
			expr := regexp.QuoteMeta(glob)
			expr = strings.ReplaceAll(expr, `\*\*`, "\x00")
			expr = strings.ReplaceAll(expr, `\*`, "[^/]*")
			expr = strings.ReplaceAll(expr, "\x00", ".*")
			if regexp.MustCompile("^" + expr + "$").MatchString(path) {
				run = !not
			}
		}
		return run
	}
	for path, want := range map[string]bool{
		"cmd/hotam/land.go": true, "cmd/hotam/init_project.go": true, "cmd/hotam/large_spec_test.go": true,
		"internal/generator/atoms.go": true, "internal/recorder/canon/hotamspec.go": true, "go.mod": true,
		"internal/gate/gate_test.go": false, "cmd/hotam/land_test.go": false, "docs/QUICKSTART-CONSUMER.md": false,
		"internal/selfspec/requirements_gate.go": false, "internal/selfspec/merge.go": true,
		"domains/hotam-spec-self/docs/gen/SPEC.md": false,
	} {
		if got := starts(path); got != want {
			t.Errorf("a change in %s starts the measurement: %v, want %v", path, got, want)
		}
	}
}
