package invariants

import (
	"regexp"
	"strings"
)

// Baseline is the violations a graph showed before a write: check+id to the
// messages reported under it.
type Baseline map[string][][]string

// NewBaseline fails when the checks reached no verdict: there is then nothing to
// tell a new violation from an old one by.
func NewBaseline(vs []Violation) (Baseline, error) {
	if err := Undecided(vs); err != nil {
		return nil, err
	}
	out := Baseline{}
	for _, v := range vs {
		key := v.Check + "\x00" + v.ID
		out[key] = append(out[key], debtWords(v.Message))
	}
	return out, nil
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

var (
	// A position (":42", ":42:7") or a counter ("=2") at the end of a word.
	volatileSuffix = regexp.MustCompile(`((:[0-9]+){1,2}|=[0-9]+)$`)
	// A whole word that changes on its own: counters and ratios, dates,
	// durations, addresses, long hashes. An id with letters is none of these.
	volatileWord = regexp.MustCompile(`^([0-9/.%:+-]+|([0-9]+(\.[0-9]+)?(ns|µs|ms|s|m|h))+|0x[0-9a-f]+|[0-9a-f]{32,})$`)
	// The random number os.MkdirTemp and the go tool put into a path.
	randomInPath = regexp.MustCompile(`[0-9]{4,}`)
)

// debtWords keeps what names a breakage: no positions, counts, durations or
// temp-dir numbers, and none of the free-form tail that differs from run to
// run (test output, an execution error).
func debtWords(message string) []string {
	for _, tail := range []string{"Output:\n", "could not be executed:"} {
		if i := strings.Index(message, tail); i >= 0 {
			message = message[:i+len(tail)]
		}
	}
	const punctuation = "()[],.;:\"'`"
	var out []string
	for _, w := range strings.Fields(message) {
		w = strings.Trim(volatileSuffix.ReplaceAllString(strings.Trim(w, punctuation), ""), punctuation)
		if strings.ContainsAny(w, `/\`) {
			w = randomInPath.ReplaceAllString(w, "#")
		}
		if w != "" && !volatileWord.MatchString(w) {
			out = append(out, w)
		}
	}
	return out
}
