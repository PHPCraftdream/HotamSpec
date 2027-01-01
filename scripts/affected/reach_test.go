package main

import (
	"reflect"
	"strings"
	"testing"
)

// A tiny module: a model package, a gate package that imports it, and tests.
func reachFixture() ([]goFile, map[string]string) {
	m := modulePath
	return []goFile{
		{pkg: "internal/model", file: "internal/model/parcel.go", text: []byte(`package model

// FreeDelivery is true from 50 euros.
func FreeDelivery(cents int) bool { return cents >= 5000 }

func TooHeavy(grams int) bool { return grams > 30000 }

type Parcel struct{ Grams int }

func (p Parcel) Heavy() bool { return TooHeavy(p.Grams) }
`)},
		{pkg: "internal/model", file: "internal/model/parcel_test.go", testFile: true, text: []byte(`package model

import "testing"

func TestFreeDelivery(t *testing.T) { _ = FreeDelivery(5000) }

func TestTooHeavy(t *testing.T) { _ = TooHeavy(1) }
`)},
		{pkg: "internal/gate", file: "internal/gate/gate.go", text: []byte(`package gate

import "` + m + `/internal/model"

func Check(p model.Parcel) bool { return p.Heavy() }

func Free(c int) bool { return model.FreeDelivery(c) }
`)},
		{pkg: "internal/gate", file: "internal/gate/gate_test.go", testFile: true, text: []byte(`package gate

import (
	"path/filepath"
	"testing"
)

const selfGraph = "../../domains/self/graph.json"

func TestCheck(t *testing.T) { _ = Check(model.Parcel{}) }

func TestFree(t *testing.T) { _ = Free(1) }

func TestReadsSelf(t *testing.T) { _ = selfGraph }

func TestReadsCorpus(t *testing.T) { _ = filepath.Join("testdata", "corpus") }

func TestBuildsTheBinary(t *testing.T) { _ = "./cmd/hotam" }
`)},
		{pkg: "cmd/hotam", file: "cmd/hotam/main.go", text: []byte(`package main

import "` + m + `/internal/gate"

func main() { _ = gate.Free(1) }
`)},
	}, map[string]string{"internal/model": "model", "internal/gate": "gate", "cmd/hotam": "main"}
}

func runSelection(t *testing.T, changes ...fileChange) selection {
	t.Helper()
	files, names := reachFixture()
	idx := buildIndex(files, names)
	isGo := func(f string) bool { return strings.HasSuffix(f, ".go") && !strings.Contains(f, "testdata/") }
	pkgOf := func(f string) string { return f[:strings.LastIndex(f, "/")] }
	return selectTests(idx, changes, isGo, pkgOf, names)
}

// A changed function selects the tests that call it, in its own package and
// through imports, and no other test.
func TestChangedFunctionSelectsTheTestsThatReachIt(t *testing.T) {
	sel := runSelection(t, fileChange{file: "internal/model/parcel.go", current: []lineRange{{6, 6}}})
	want := map[string][]string{"internal/model": {"TestTooHeavy"}, "internal/gate": {"TestCheck"}}
	if !reflect.DeepEqual(sel.tests, want) {
		t.Fatalf("got %v, want %v", sel.tests, want)
	}
}

// A changed doc comment is a change to its declaration: the phrase the
// engine reads is part of it.
func TestChangedDocCommentSelectsLikeItsDeclaration(t *testing.T) {
	sel := runSelection(t, fileChange{file: "internal/model/parcel.go", current: []lineRange{{3, 3}}})
	if got := sel.tests["internal/model"]; !reflect.DeepEqual(got, []string{"TestFreeDelivery"}) {
		t.Fatalf("model: got %v", got)
	}
	if got := sel.tests["internal/gate"]; !reflect.DeepEqual(got, []string{"TestBuildsTheBinary", "TestFree"}) {
		t.Fatalf("gate: got %v (a test that builds the binary reaches what main reaches)", got)
	}
}

// A change outside every declaration (an import) touches the whole file.
func TestChangeOutsideDeclarationsTouchesTheFile(t *testing.T) {
	sel := runSelection(t, fileChange{file: "internal/gate/gate.go", current: []lineRange{{3, 3}}})
	if got := sel.tests["internal/gate"]; !reflect.DeepEqual(got, []string{"TestBuildsTheBinary", "TestCheck", "TestFree"}) {
		t.Fatalf("got %v", got)
	}
}

// A removed declaration, seen only in the base version, still selects the
// tests that name it.
func TestRemovedDeclarationSelectsFromTheBase(t *testing.T) {
	base := []byte("package model\n\nfunc Gone() {}\n")
	sel := runSelection(t, fileChange{file: "internal/model/old.go", whole: true, baseText: base})
	if len(sel.tests) != 0 {
		t.Fatalf("nothing names Gone, got %v", sel.tests)
	}
	sel = runSelection(t, fileChange{file: "internal/model/parcel.go", base: []lineRange{{3, 4}}, current: []lineRange{{3, 2}},
		baseText: []byte("package model\n\n// FreeDelivery doc.\nfunc FreeDelivery(cents int) bool { return true }\n")})
	if got := sel.tests["internal/model"]; !reflect.DeepEqual(got, []string{"TestFreeDelivery"}) {
		t.Fatalf("got %v", got)
	}
}

// A data file is reached by the test declarations that spell its path: a
// literal relative to the package, a filepath.Join run, a base name.
func TestDataFileSelectsTheTestsThatNameIt(t *testing.T) {
	sel := runSelection(t, fileChange{file: "domains/self/graph.json"})
	if got := sel.tests["internal/gate"]; !reflect.DeepEqual(got, []string{"TestReadsSelf"}) {
		t.Fatalf("graph change: got %v", got)
	}
	sel = runSelection(t, fileChange{file: "internal/gate/testdata/corpus/parcels/corpus.json"})
	if got := sel.tests["internal/gate"]; !reflect.DeepEqual(got, []string{"TestReadsCorpus"}) {
		t.Fatalf("fixture change: got %v", got)
	}
	if sel := runSelection(t, fileChange{file: "domains/other/notes.md"}); len(sel.tests) != 0 {
		t.Fatalf("a file no test names selects nothing, got %v", sel.tests)
	}
}

// A method is reached through any call of its name.
func TestMethodIsReachedByName(t *testing.T) {
	sel := runSelection(t, fileChange{file: "internal/model/parcel.go", current: []lineRange{{10, 10}}})
	if got := sel.tests["internal/gate"]; !reflect.DeepEqual(got, []string{"TestCheck"}) {
		t.Fatalf("got %v", got)
	}
}

func TestParseHunks(t *testing.T) {
	current, base := parseHunks("diff --git a/x b/x\n@@ -3,2 +3,0 @@\n-a\n-b\n@@ -10 +8,3 @@ func f() {\n")
	if !reflect.DeepEqual(current, []lineRange{{4, 3}, {8, 10}}) || !reflect.DeepEqual(base, []lineRange{{3, 4}, {10, 10}}) {
		t.Fatalf("current %v base %v", current, base)
	}
}

// The plan runs tree readers and packages whose TestMain is reached whole,
// keeps a selected package with no reached test as compiled only, and gives
// narrowed packages one -run pattern.
func TestPlanFromSelection(t *testing.T) {
	sel := selection{tests: map[string][]string{"internal/gate": {"TestCheck"}, "internal/query": {"TestQ"}}, whole: map[string]bool{"cmd/hotam": true}}
	counts := map[string]int{"internal/gate": 5, "internal/query": 2, "internal/model": 3, "cmd/hotam": 9, "internal/repohygiene": 1}
	plan := planFrom(sel, []string{"./internal/gate", "./internal/model"}, counts, true)
	if !reflect.DeepEqual(plan.whole, []string{"./cmd/hotam", "./internal/repohygiene"}) {
		t.Fatalf("whole: %v", plan.whole)
	}
	if !reflect.DeepEqual(plan.narrowed, map[string][]string{"./internal/gate": {"TestCheck"}, "./internal/model": {}, "./internal/query": {"TestQ"}}) {
		t.Fatalf("narrowed: %v", plan.narrowed)
	}
	cmds := plan.commands(true)
	if len(cmds) != 2 || !contains(cmds[0], "./cmd/hotam") || !contains(cmds[1], "^(TestCheck|TestQ)$") || !contains(cmds[1], "-short") {
		t.Fatalf("commands: %v", cmds)
	}
}

// encoding/json, fmt, errors and sort call these methods without a call in the
// module: a change to one reaches whoever can hold a value of the type.
func TestImplicitlyCalledMethodReachesItsType(t *testing.T) {
	for _, method := range []string{"MarshalJSON", "UnmarshalJSON", "MarshalText", "String", "Error", "Format", "Less"} {
		src := "package model\n\ntype Money int\n\nfunc (m *Money) " + method + "() {}\n\ntype Bill struct{ Total Money }\n"
		files := []goFile{
			{pkg: "internal/model", file: "internal/model/money.go", text: []byte(src)},
			{pkg: "internal/model", file: "internal/model/money_test.go", testFile: true, text: []byte(
				"package model\n\nimport (\n\t\"encoding/json\"\n\t\"testing\"\n)\n\nfunc TestBill(t *testing.T) { _, _ = json.Marshal(Bill{}) }\n\nfunc TestOther(t *testing.T) {}\n")},
		}
		names := map[string]string{"internal/model": "model"}
		sel := selectTests(buildIndex(files, names),
			[]fileChange{{file: "internal/model/money.go", current: []lineRange{{5, 5}}}},
			func(string) bool { return true }, func(string) string { return "internal/model" }, names)
		if got := sel.tests["internal/model"]; !reflect.DeepEqual(got, []string{"TestBill"}) {
			t.Errorf("%s: got %v", method, got)
		}
	}
}

// A constant of an iota block carries its type, so it is reached with it.
func TestIotaConstantIsReachedThroughItsType(t *testing.T) {
	files := []goFile{
		{pkg: "p", file: "p/a.go", text: []byte("package p\n\ntype State int\n\nfunc (s State) String() string { return \"\" }\n\nconst (\n\tOpen State = iota\n\tClosed\n)\n")},
		{pkg: "p", file: "p/a_test.go", testFile: true, text: []byte("package p\n\nimport \"testing\"\n\nfunc TestClosed(t *testing.T) { _ = Closed }\n")},
	}
	names := map[string]string{"p": "p"}
	sel := selectTests(buildIndex(files, names), []fileChange{{file: "p/a.go", current: []lineRange{{5, 5}}}},
		func(string) bool { return true }, func(string) string { return "p" }, names)
	if got := sel.tests["p"]; !reflect.DeepEqual(got, []string{"TestClosed"}) {
		t.Fatalf("got %v", got)
	}
}

// A document no test ties to by path runs its reader packages whole; a tied
// one leaves them narrowed.
func TestUnlinkedDocumentRunsItsReadersWhole(t *testing.T) {
	m := modulePath
	pkgs := []pkg{{ImportPath: m + "/internal/gate"}, {ImportPath: m + "/internal/loader"}}
	files, names := reachFixture()
	idx := buildIndex(files, names)
	for file, want := range map[string]map[string]bool{
		"domains/self/graph.json": {"internal/loader": true},
		"docs/notes.md":           {"internal/gate": true, "internal/loader": true},
		"README.md":               {},
	} {
		sel := selection{whole: map[string]bool{}}
		runUnlinkedWhole(idx, pkgs, []string{file}, sel)
		if !reflect.DeepEqual(sel.whole, want) {
			t.Errorf("%s: got %v, want %v", file, sel.whole, want)
		}
	}
}

// A Go file that is embedded is read as text: a change of one constant in it reaches
// those who use the constant and those who read the text, in another package too.
func TestChangedEmbeddedSourceReachesItsReaders(t *testing.T) {
	files := []goFile{
		{pkg: "canon", file: "canon/rec.go", text: []byte("package canon\n\nconst Env = \"A\"\n\nconst Other = \"B\"\n")},
		{pkg: "canon", file: "canon/embed.go", text: []byte("package canon\n\nimport _ \"embed\"\n\n//go:embed rec.go\nvar Source string\n")},
		{pkg: "canon", file: "canon/rec_test.go", testFile: true, text: []byte("package canon\n\nimport \"testing\"\n\nfunc TestEnv(t *testing.T) { _ = Env }\n\nfunc TestOther(t *testing.T) { _ = Other }\n")},
		{pkg: "gate", file: "gate/gate_test.go", testFile: true, text: []byte("package gate\n\nimport (\n\t\"testing\"\n\n\t\"" + modulePath + "/canon\"\n)\n\nfunc TestText(t *testing.T) { _ = canon.Source }\n")},
	}
	names := map[string]string{"canon": "canon", "gate": "gate"}
	isGo := func(string) bool { return true }
	pkgOf := func(f string) string { return f[:strings.LastIndex(f, "/")] }
	sel := selectTests(buildIndex(files, names), []fileChange{{file: "canon/rec.go", current: []lineRange{{3, 3}}}}, isGo, pkgOf, names)
	if want := map[string][]string{"canon": {"TestEnv"}, "gate": {"TestText"}}; !reflect.DeepEqual(sel.tests, want) {
		t.Errorf("selected %v, want %v", sel.tests, want)
	}
}
