// Command described fails when a requirement that executed code described in the
// base revision no longer is: its atom became hand-written text, or its test
// stopped recording a story or examples. A new description needs nothing.
//
// Both sides are read from the generated COVERAGE.md, so no list is kept by
// hand. A loss on purpose is accepted when the change itself adds a line to
// CHANGELOG.md, one per requirement:
//
//   - No longer described by executed code: `R-example` — the reason.
//
// A rejected requirement is no loss.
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
	"strconv"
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
	var before [2]string
	for i, path := range []string{coverage, changelog} {
		data, err := exec.Command("git", "show", base+":"+path).Output()
		if err != nil {
			return fmt.Errorf("read %s of %s: %w", path, base, err)
		}
		before[i] = string(data)
	}
	var now [3]string
	for i, path := range []string{coverage, graph, changelog} {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		now[i] = string(data)
	}
	was, err := described(before[0])
	if err != nil {
		return fmt.Errorf("%s of %s: %w", coverage, base, err)
	}
	is, err := described(now[0])
	if err != nil {
		return fmt.Errorf("%s: %w", coverage, err)
	}
	if len(was) == 0 {
		return fmt.Errorf("%s of %s names no described requirement: the format changed, or the comparison is broken", coverage, base)
	}
	rejected, err := rejectedIDs(now[1])
	if err != nil {
		return err
	}
	if lost := lostDescriptions(was, is, append(rejected, retired(before[1], now[2])...)); len(lost) > 0 {
		return fmt.Errorf("executed code no longer describes %s: restore the atom, story or examples, or add to %s a line for each:\n%s`%s` — the reason", strings.Join(lost, ", "), changelog, retiredPrefix, lost[0])
	}
	fmt.Printf("described by executed code: %d, in %s %d; none lost\n", len(is), base, len(was))
	return nil
}

const recorded = "· scenario"

var total = regexp.MustCompile(`(?m)^\*\*(\d+) of \d+ requirements with a linked test record a scenario or examples`)

var row = regexp.MustCompile("^\\| `(R-[a-z0-9-]+)` \\|.*" + recorded)

// described lists the requirements whose linked test records a story or
// examples. A row that says so and cannot be read, or a number other than the
// one the document counts from the graph, is an error, so a new format never
// hides a requirement.
func described(text string) ([]string, error) {
	var ids []string
	for line := range strings.Lines(text) {
		if !strings.HasPrefix(line, "|") || !strings.Contains(line, recorded) {
			continue
		}
		m := row.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("cannot read the requirement of the row %q", strings.TrimSpace(line))
		}
		if !slices.Contains(ids, m[1]) {
			ids = append(ids, m[1])
		}
	}
	if m := total.FindStringSubmatch(text); m == nil || m[1] != strconv.Itoa(len(ids)) {
		return nil, fmt.Errorf("the table names %d described requirements and the summary %q: the format changed", len(ids), m)
	}
	return ids, nil
}

func lostDescriptions(was, is, accepted []string) []string {
	var lost []string
	for _, id := range was {
		if !slices.Contains(is, id) && !slices.Contains(accepted, id) {
			lost = append(lost, id)
		}
	}
	return lost
}

const retiredPrefix = "- No longer described by executed code: "

var retiredLine = regexp.MustCompile("^" + retiredPrefix + "`(R-[a-z0-9-]+)` — \\S")

// retired lists the requirements given up in the lines the changelog gained
// since before: an older line, about another change, accepts nothing.
func retired(before, now string) []string {
	old := map[string]bool{}
	for line := range strings.Lines(before) {
		old[strings.TrimSpace(line)] = true
	}
	var ids []string
	for line := range strings.Lines(now) {
		if m := retiredLine.FindStringSubmatch(line); m != nil && !old[strings.TrimSpace(line)] {
			ids = append(ids, m[1])
		}
	}
	return ids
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
