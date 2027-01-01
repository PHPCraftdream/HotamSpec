package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	largeSpecEnv      = "HOTAM_LARGE_SPEC"
	largeSpecPackages = 30
	largeSpecTypes    = 7 // per package
	largeSpecMethods  = 5 // per type
)

// largeSpecPackage writes one package: every method is an atom with its own fact.
func largeSpecPackage(pkg, bonus int) (model, test string) {
	var m, tt strings.Builder
	fmt.Fprintf(&m, "package p%02d\n", pkg)
	fmt.Fprintf(&tt, "package p%02d\n\nimport (\n\t\"testing\"\n\n\t\"main-spec/hotamspec\"\n)\n", pkg)
	for i := range largeSpecTypes {
		typ := fmt.Sprintf("Order%02dx%d", pkg, i)
		fmt.Fprintf(&m, "\ntype %s struct{ Base int }\n", typ)
		for k := range largeSpecMethods {
			add := k
			if i == 0 && k == 0 {
				add += bonus
			}
			fmt.Fprintf(&m, "\n// Amount %d of order kind %d in area %d\nfunc (o %s) Amount%d() int { return o.Base + %d }\n", k, i, pkg, typ, k, add)
			fmt.Fprintf(&tt, "\nfunc Test%sAmount%d(t *testing.T) { hotamspec.Fact(t, %s{Base: 100}.Amount%d, %d) }\n", typ, k, typ, k, 100+add)
		}
	}
	return m.String(), tt.String()
}

// notRunOnce reads the names the packages left ("p00 p01 ") and tells which of them did
// not run exactly once.
func notRunOnce(left string, packages int) []string {
	times := map[string]int{}
	for _, name := range strings.Fields(left) {
		times[name]++
	}
	var wrong []string
	for pkg := range packages {
		if name := fmt.Sprintf("p%02d", pkg); times[name] != 1 {
			wrong = append(wrong, fmt.Sprintf("%s ran %d times", name, times[name]))
		}
	}
	return wrong
}

func TestNotRunOnce(t *testing.T) {
	t.Parallel()
	for left, want := range map[string]int{"p00 p01 p02 ": 0, "p02 p00 p01 ": 0, "": 3, "p00 p01 ": 1, "p00 p01 p02 p02 ": 1, "p00 p00 p01 p01 p02 p02 ": 3} {
		if got := notRunOnce(left, 3); len(got) != want {
			t.Errorf("%q: %v", left, got)
		}
	}
}

// TestLargeSpec measures the everyday commands on about a thousand atoms in
// thirty packages. It runs only when asked (.github/workflows/large-spec.yml):
// it is a measurement, not a gate, and heavy for a developer's machine.
func TestLargeSpec(t *testing.T) {
	if os.Getenv(largeSpecEnv) == "" {
		t.Skip("a measurement: set " + largeSpecEnv + "=1 to run it, normally in CI")
	}
	bin, dir := buildSharedHotamBinary(t), t.TempDir()
	env := filteredEnv(t, "HOTAM_SPEC_PROJECT_ROOT", "HOTAM_SPEC_DOMAINS_ROOT")
	project := filepath.Join(dir, "big")
	const today = "2026-12-25"
	var rows []string
	took := map[string]time.Duration{}
	run := func(what, cwd string, args ...string) string {
		t.Helper()
		cmd := exec.Command(bin, args...)
		cmd.Dir, cmd.Env = cwd, env
		start := time.Now()
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", what, err, boundedForError(out))
		}
		took[what] = time.Since(start)
		rows = append(rows, fmt.Sprintf("| %s | %.1f s |", what, took[what].Seconds()))
		return string(out)
	}
	run("init-project", dir, "init-project", project, "--today", today)
	write := func(pkg, bonus int) {
		t.Helper()
		model, test := largeSpecPackage(pkg, bonus)
		base := filepath.Join(project, "domains", "main", "spec", "model", fmt.Sprintf("p%02d", pkg))
		if err := os.MkdirAll(base, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, body := range map[string]string{"model.go": model, "model_test.go": test} {
			if err := os.WriteFile(filepath.Join(base, name), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	for pkg := range largeSpecPackages {
		write(pkg, 0)
	}
	// Every package tells how often a command runs it.
	runs := filepath.Join(dir, "runs")
	env = append(env, "HOTAM_LARGE_SPEC_RUNS="+runs)
	for pkg := range largeSpecPackages {
		counter := fmt.Sprintf("package p%02d\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestMain(m *testing.M) {\n"+
			"\tf, err := os.OpenFile(os.Getenv(\"HOTAM_LARGE_SPEC_RUNS\"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)\n"+
			"\tif err == nil {\n\t\t_, err = f.WriteString(\"p%02d \")\n\t}\n\tif err == nil {\n\t\terr = f.Close()\n\t}\n"+
			"\tif err != nil {\n\t\tpanic(err)\n\t}\n\tos.Exit(m.Run())\n}\n", pkg, pkg)
		if err := os.WriteFile(filepath.Join(project, "domains", "main", "spec", "model", fmt.Sprintf("p%02d", pkg), "main_test.go"), []byte(counter), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// once requires that command runs the tests of every package one time.
	once := func(what string, command func()) {
		t.Helper()
		if err := os.WriteFile(runs, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		command()
		data, err := os.ReadFile(runs)
		if err != nil {
			t.Fatal(err)
		}
		if wrong := notRunOnce(string(data), largeSpecPackages); len(wrong) > 0 {
			t.Errorf("%s: %s", what, strings.Join(wrong, ", "))
		}
	}
	dryRun := func(what string) (report, hash string) {
		t.Helper()
		report = run(what, project, "sync-domain", "--domain", "domains/main", "--today", today)
		_, hash, _ = strings.Cut(report, "diff-hash: ")
		return report, strings.TrimSpace(hash)
	}
	confirm := func(what, hash string) {
		t.Helper()
		run(what, project, "sync-domain", "--domain", "domains/main", "--today", today, "--confirm-hash", hash)
	}

	atoms := largeSpecPackages * largeSpecTypes * largeSpecMethods
	report, hash := dryRun("sync-domain, dry run, everything new")
	if got := strings.Count(report, "[ADDED] R-"); got != atoms {
		t.Fatalf("%d atoms reported, want %d", got, atoms)
	}
	confirm("sync-domain, write", hash)
	const unchangedSync, unchangedCheck = "sync-domain, dry run, no change", "all-violations, no change"
	run("gen-spec --spec, no change", project, "gen-spec", "--domain", "domains/main", "--spec", "--claude-md", "CLAUDE.md", "--today", today)
	unchanged := func() {
		t.Helper()
		if report, _ := dryRun(unchangedSync); !strings.Contains(report, "no differences") {
			t.Errorf("a second run found differences:\n%s", boundedForError([]byte(report)))
		}
	}
	check := func() { run(unchangedCheck, project, "all-violations", "--domain", "domains/main") }
	once(unchangedSync, unchanged)
	once(unchangedCheck, check)
	// A sync with nothing to do costs about one check of the domain. One pair may meet a
	// slow moment of the machine: a high ratio is measured twice more, on the same state.
	ratio := func() float64 { return took[unchangedSync].Seconds() / took[unchangedCheck].Seconds() }
	ratios := []float64{ratio()}
	for len(ratios) < 3 && ratios[0] > 2 {
		once(fmt.Sprintf("%s, pair %d", unchangedSync, len(ratios)+1), unchanged)
		once(fmt.Sprintf("%s, pair %d", unchangedCheck, len(ratios)+1), check)
		ratios = append(ratios, ratio())
	}
	slices.Sort(ratios)
	if median := ratios[len(ratios)/2]; median > 2 {
		t.Errorf("an unchanged sync takes %.1f times as long as all-violations: %.1f", median, ratios)
	}
	run("what-now", project, "what-now", "--domain", "domains/main")

	write(0, 1000)
	report, hash = dryRun("sync-domain, dry run, one atom changed")
	if !strings.Contains(report, "[CHANGED] R-order00x0-amount0\n") || strings.Count(report, "[CHANGED] ") != 1 || strings.Contains(report, "[ADDED]") {
		t.Errorf("one atom changed and nothing else:\n%s", boundedForError([]byte(report)))
	}
	confirm("sync-domain, write, one atom changed", hash)
	run("all-violations, after the change", project, "all-violations", "--domain", "domains/main")
	proposal := filepath.Join(dir, "newcomer.json")
	if err := os.WriteFile(proposal, []byte(`{"kind":"Stakeholder","id":"newcomer","name":"Newcomer","domain":"x","why":"w"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	run("land, one stakeholder", project, "land", "--domain", "domains/main", "--today", today, proposal)

	table := fmt.Sprintf("### %d atoms in %d packages\n\n| Command | Time |\n|---|---:|\n%s\n", atoms, largeSpecPackages, strings.Join(rows, "\n"))
	t.Log("\n" + table)
	if path := os.Getenv("GITHUB_STEP_SUMMARY"); path != "" {
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		if _, err := f.WriteString(table); err != nil {
			t.Fatal(err)
		}
	}
}
