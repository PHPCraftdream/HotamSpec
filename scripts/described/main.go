// Command described fails when a requirement that executed code described in the
// base revision no longer is: its atom became hand-written text, or its test
// stopped recording a story or examples. A new description needs nothing.
//
// Both sides are read from the generated COVERAGE.md, so no list is kept by
// hand. A loss on purpose is accepted when CHANGELOG.md names the requirement
// among its unreleased changes; a rejected requirement is no loss.
//
// Usage: go run ./scripts/described -base REF
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
)

const (
	coverage  = "domains/hotam-spec-self/docs/gen/COVERAGE.md"
	graph     = "domains/hotam-spec-self/graph.json"
	changelog = "CHANGELOG.md"
)

func main() {
	base := flag.String("base", "origin/master", "revision to compare with")
	flag.Parse()
	if err := run(*base); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(base string) error {
	before, err := exec.Command("git", "show", base+":"+coverage).Output()
	if err != nil {
		return fmt.Errorf("read %s of %s: %w", coverage, base, err)
	}
	var now [3]string
	for i, path := range []string{coverage, graph, changelog} {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		now[i] = string(data)
	}
	was, is := described(string(before)), described(now[0])
	if len(was) == 0 {
		return fmt.Errorf("%s of %s names no described requirement: the format changed, or the comparison is broken", coverage, base)
	}
	rejected, err := rejectedIDs(now[1])
	if err != nil {
		return err
	}
	if lost := lostDescriptions(was, is, rejected, unreleased(now[2])); len(lost) > 0 {
		return fmt.Errorf("executed code no longer describes %s: restore the atom, story or examples, or name each in %s with the reason", strings.Join(lost, ", "), changelog)
	}
	fmt.Printf("described by executed code: %d, in %s %d; none lost\n", len(is), base, len(was))
	return nil
}

var row = regexp.MustCompile("(?m)^\\| `(R-[a-z0-9-]+)` \\|.*· scenario")

// described lists the requirements whose linked test records a story or examples.
func described(text string) []string {
	var ids []string
	for _, m := range row.FindAllStringSubmatch(text, -1) {
		if !slices.Contains(ids, m[1]) {
			ids = append(ids, m[1])
		}
	}
	return ids
}

func lostDescriptions(was, is, rejected []string, notes string) []string {
	var lost []string
	for _, id := range was {
		named := regexp.MustCompile(regexp.QuoteMeta(id) + `([^a-z0-9-]|$)`).MatchString(notes)
		if !slices.Contains(is, id) && !slices.Contains(rejected, id) && !named {
			lost = append(lost, id)
		}
	}
	return lost
}

func rejectedIDs(graphJSON string) ([]string, error) {
	var g struct {
		Requirements []struct{ ID, Status string }
	}
	if err := json.Unmarshal([]byte(graphJSON), &g); err != nil {
		return nil, fmt.Errorf("read %s: %w", graph, err)
	}
	var ids []string
	for _, r := range g.Requirements {
		if r.Status == "REJECTED" {
			ids = append(ids, r.ID)
		}
	}
	return ids, nil
}

// unreleased is the part of the changelog about changes not released yet.
func unreleased(text string) string {
	_, rest, found := strings.Cut(text, "\n## [Unreleased]")
	if !found {
		return ""
	}
	notes, _, _ := strings.Cut(rest, "\n## [")
	return notes
}
