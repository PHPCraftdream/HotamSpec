package invariants

import (
	"regexp"
	"strings"
)

// Baseline is the violations a graph showed before a write: check+id to the
// messages reported under it.
type Baseline map[string][][]string

func NewBaseline(vs []Violation) Baseline {
	out := Baseline{}
	for _, v := range vs {
		key := v.Check + "\x00" + v.ID
		out[key] = append(out[key], debtWords(v.Message))
	}
	return out
}

// Carries reports whether v is debt the baseline already showed: same check
// and id, and a message saying nothing the old one did not. A second breakage
// under an old key is new; a partly repaired list is not.
func (b Baseline) Carries(v Violation) bool {
	words := debtWords(v.Message)
next:
	for _, old := range b[v.Check+"\x00"+v.ID] {
		left := make(map[string]int, len(old))
		for _, w := range old {
			left[w]++
		}
		for _, w := range words {
			if left[w] == 0 {
				continue next
			}
			left[w]--
		}
		return true
	}
	return false
}

var volatileWord = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?(s|ms|µs)?$`)

// debtWords drops counts, durations and the free-form tail that differs from
// run to run (test output, an execution error).
func debtWords(message string) []string {
	for _, tail := range []string{"Output:\n", "could not be executed:"} {
		if i := strings.Index(message, tail); i >= 0 {
			message = message[:i+len(tail)]
		}
	}
	var out []string
	for _, w := range strings.Fields(message) {
		w = strings.Trim(w, "()[],.;:\"'`")
		if w != "" && !volatileWord.MatchString(w) {
			out = append(out, w)
		}
	}
	return out
}
