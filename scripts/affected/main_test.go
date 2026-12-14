package main

import (
	"reflect"
	"testing"
)

func fixture() []pkg {
	m := modulePath
	return []pkg{
		{ImportPath: m + "/internal/ontology"},
		{ImportPath: m + "/internal/gate", Imports: []string{m + "/internal/ontology"}},
		{ImportPath: m + "/internal/invariants", Imports: []string{m + "/internal/gate"}},
		{ImportPath: m + "/internal/query", TestImports: []string{m + "/internal/ontology"}},
		{ImportPath: m + "/internal/paths"},
		{ImportPath: m + "/cmd/hotam", Imports: []string{m + "/internal/invariants"}},
		{ImportPath: m + "/internal/loader"},
		{ImportPath: m + "/internal/diagnose"},
		{ImportPath: m + "/internal/generator"},
		{ImportPath: m + "/internal/selfspec"},
		{ImportPath: m + "/internal/repohygiene"},
	}
}

func TestChangedPackageSelectsItsReverseDependencyClosure(t *testing.T) {
	got, _ := selectPackages(fixture(), "", []string{"internal/gate/spec.go"})
	want := []string{"./cmd/hotam", "./internal/gate", "./internal/invariants"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestTestOnlyImportCountsAsADependency(t *testing.T) {
	got, _ := selectPackages(fixture(), "", []string{"internal/ontology/x.go"})
	for _, need := range []string{"./internal/query", "./internal/gate", "./cmd/hotam"} {
		if !contains(got, need) {
			t.Fatalf("%s missing from %v", need, got)
		}
	}
	if contains(got, "./internal/paths") {
		t.Fatalf("an unrelated package must not be selected: %v", got)
	}
}

func TestDomainFilesSelectPackagesThatReadRealDomains(t *testing.T) {
	got, reason := selectPackages(fixture(), "", []string{"domains/hotam-spec-self/graph.json"})
	if reason == "" || !contains(got, "./internal/invariants") || !contains(got, "./cmd/hotam") || contains(got, "./internal/paths") {
		t.Fatalf("got %v (%q)", got, reason)
	}
	// Readers re-run, but their importers do not: no code of theirs changed.
	if !contains(got, "./internal/gate") || contains(got, "./internal/query") {
		t.Fatalf("a domain-file change must select readers only, got %v", got)
	}
}

func TestBuildDefinitionChangeSelectsEverything(t *testing.T) {
	got, _ := selectPackages(fixture(), "", []string{"go.mod"})
	if len(got) != len(fixture()) {
		t.Fatalf("got %d packages, want all %d", len(got), len(fixture()))
	}
}

func TestNoRelevantChangeSelectsNothing(t *testing.T) {
	if got, _ := selectPackages(fixture(), "", []string{"README.txt"}); len(got) != 0 {
		t.Fatalf("got %v, want none", got)
	}
}

func contains(set []string, v string) bool {
	for _, s := range set {
		if s == v {
			return true
		}
	}
	return false
}
