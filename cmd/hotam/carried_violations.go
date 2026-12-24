package main

import (
	"fmt"
	"io"

	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
)

// splitCarried separates the violations found after a write into those the
// write introduced and those its baseline — the graph's violations before the
// write, as the pre-write gate saw them — already showed. Only introduced
// violations fail the write. The pre-write gates refuse a write that would add
// a violation, so whatever else remains is debt the domain already carried: a
// write never has to clear unrelated debt first, and never adds to it. A nil
// baseline carries nothing over, so the check stays as strict as before.
func splitCarried(after []invariants.Violation, baseline map[string]struct{}) (introduced, carried []invariants.Violation) {
	for _, v := range after {
		// Code ahead of graph.json is never a write's doing, and the pre-write
		// gates cannot see it (it is a disk comparison), so it is always carried.
		if _, ok := baseline[v.Check+"\x00"+v.ID]; ok || v.Check == requirementsSyncedCheck {
			carried = append(carried, v)
		} else {
			introduced = append(introduced, v)
		}
	}
	return introduced, carried
}

// printCarried lists the violations a write carried over, one per line.
func printCarried(out io.Writer, carried []invariants.Violation) {
	for _, v := range carried {
		fmt.Fprintf(out, "[carried] [%s] %s: %s\n", v.Check, v.ID, v.Message)
	}
}

// landedTail closes the success line of a write: "0 violations" on a clean
// domain, otherwise how many violations the write found and left in place.
func landedTail(carried []invariants.Violation) string {
	if len(carried) == 0 {
		return "0 violations"
	}
	return fmt.Sprintf("%d violation(s) carried over from before this write (`hotam all-violations` lists them)", len(carried))
}

// carriedStrings renders carried violations for a JSON result.
func carriedStrings(carried []invariants.Violation) []string {
	out := []string{}
	for _, v := range carried {
		out = append(out, fmt.Sprintf("[%s] %s: %s", v.Check, v.ID, v.Message))
	}
	return out
}
