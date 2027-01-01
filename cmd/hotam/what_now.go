package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/PHPCraftdream/HotamSpec/internal/diagnose"
	"github.com/PHPCraftdream/HotamSpec/internal/mirror"
)

func cmdWhatNow(args []string) error {
	return whatNowCommand(args, os.Stdout)
}

// whatNowCommand is the what-now command writing to stdout.
func whatNowCommand(args []string, stdout io.Writer) error {
	fs := newFlagSet("what-now")
	domain := fs.String("domain", "", "domain directory (default: "+defaultDomainRel+")")
	limit := fs.Int("limit", 20, "maximum number of signals to print")
	todayFlag := fs.String("today", "", "date in YYYY-MM-DD format (default: system date)")
	asJSON := fs.Bool("json", false, "emit machine-readable JSON")
	if err := parseCommandFlags(fs, args, 0); err != nil {
		return err
	}

	domainDir, err := resolveDomain(*domain)
	if err != nil {
		return err
	}
	today := *todayFlag
	if today == "" {
		today = time.Now().Format("2006-01-02")
	}
	g, err := loadDomainGraph(domainDir)
	if err != nil {
		return err
	}
	signals := diagnose.ActionsFirst(diagnose.DiagnoseSignals(g, today))
	if *asJSON {
		return printJSONTo(stdout, limitSignals(signals, *limit))
	}
	fmt.Fprintln(stdout, formatSignals(signals, *limit))
	// The reading band is live and outside the diagnosis: it reads the source
	// and the mark store, so it stays out of --json (the signal contract) and
	// out of every generated document.
	marks, err := mirror.Load(domainDir)
	if err != nil {
		fmt.Fprintf(stdout, "\n[reading] unavailable: %v\n", err)
		return nil
	}
	if band := readingBand(mirror.Take(g, marks), shownPath(domainDir)); band != "" {
		fmt.Fprintln(stdout)
		fmt.Fprintln(stdout, band)
	}
	return nil
}

func whatNow(domainDir string, limit int, today string) (string, error) {
	g, err := loadDomainGraph(domainDir)
	if err != nil {
		return "", err
	}
	return formatSignals(diagnose.ActionsFirst(diagnose.DiagnoseSignals(g, today)), limit), nil
}

// limitSignals applies the same truncation logic as formatSignals but returns
// the raw signal slice for JSON marshaling. It ensures a non-nil slice so
// `--json` always emits `[]` on a clean graph instead of `null`.
func limitSignals(signals []diagnose.Signal, limit int) []diagnose.Signal {
	if limit < 0 {
		limit = len(signals)
	}
	end := limit
	if end > len(signals) {
		end = len(signals)
	}
	out := make([]diagnose.Signal, end)
	copy(out, signals[:end])
	return out
}

// maxCollapsedIDs is the number of distinct target ids shown verbatim in a
// collapsed what-now line before the remainder are summarised as "(and N more)".
const maxCollapsedIDs = 8

func formatSignals(signals []diagnose.Signal, limit int) string {
	if len(signals) == 0 {
		return "none — graph clean"
	}
	if limit < 0 {
		limit = len(signals)
	}
	end := limit
	if end > len(signals) {
		end = len(signals)
	}
	limited := signals[:end]

	groups := groupSignals(limited)
	out := make([]string, 0, len(groups)+1)
	if _, ok := diagnose.NextAction(signals); !ok {
		out = append(out, "none — graph clean")
	}
	for _, grp := range groups {
		if isCollapsible(grp) {
			out = append(out, formatCollapsedGroup(grp))
		} else {
			for _, s := range grp.signals {
				out = append(out, formatSingleSignal(s))
			}
		}
	}
	return joinLines(out)
}

func formatSingleSignal(s diagnose.Signal) string {
	return fmt.Sprintf("[P%d] %s on %s — %s", s.Priority, priorityLabel(s.Priority), s.Target, s.Message)
}

// formatCollapsedGroup renders a group of same-(check, priority) signals
// affecting distinct nodes as ONE line:
//
//	[P7] ADVISORY ×16: <representative message> — ids: R-a, R-b, ... (and N more)
//
// The representative message is the first member's: within a group messages differ
// only by the target id, so it speaks for all and the id list gives the scope.
func formatCollapsedGroup(grp signalGroup) string {
	first := grp.signals[0]
	return fmt.Sprintf("[P%d] %s ×%d: %s — ids: %s",
		first.Priority, priorityLabel(first.Priority), len(grp.signals),
		first.Message, collapsedIDList(grp.signals),
	)
}

func collapsedIDList(signals []diagnose.Signal) string {
	names := make([]string, 0, len(signals))
	for _, s := range signals {
		names = append(names, s.Target)
	}
	if len(names) <= maxCollapsedIDs {
		return strings.Join(names, ", ")
	}
	shown := names[:maxCollapsedIDs]
	return fmt.Sprintf("%s (and %d more)", strings.Join(shown, ", "), len(names)-maxCollapsedIDs)
}

type groupKey struct {
	check    string
	priority int
	says     string // the message without its target: another owner or question is another line
}

type signalGroup struct {
	key     groupKey
	signals []diagnose.Signal
}

// groupSignals collects signals that say the same of different nodes into groups in first-appearance
// order. Because DiagnoseSignals returns a slice sorted by priority (then target,
// then message), first-appearance order keeps priority bands contiguous and
// ascending, so the rendered output stays priority-sorted.
func groupSignals(signals []diagnose.Signal) []signalGroup {
	var groups []signalGroup
	index := map[groupKey]int{}
	for _, s := range signals {
		k := groupKey{s.Check, s.Priority, withoutID(s.Message, s.Target)}
		if idx, ok := index[k]; ok {
			groups[idx].signals = append(groups[idx].signals, s)
		} else {
			index[k] = len(groups)
			groups = append(groups, signalGroup{key: k, signals: []diagnose.Signal{s}})
		}
	}
	return groups
}

// withoutID blanks id where it stands by itself, not inside a longer id.
func withoutID(text, id string) string {
	var b strings.Builder
	for id != "" {
		at := strings.Index(text, id)
		if at < 0 {
			break
		}
		end := at + len(id)
		if continuesID(text[:at], true) || continuesID(text[end:], false) {
			b.WriteString(text[:end])
		} else {
			b.WriteString(text[:at] + "\x00")
		}
		text = text[end:]
	}
	return b.String() + text
}

// continuesID reports whether the text next to an id belongs to the same word.
func continuesID(next string, before bool) bool {
	r, _ := utf8.DecodeRuneInString(next)
	if before {
		r, _ = utf8.DecodeLastRuneInString(next)
	}
	return next != "" && (r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r))
}

// isCollapsible reports whether a group should be rendered as one collapsed
// line. It requires at least two signals AND all targets pairwise distinct.
// The distinct-target guard prevents collapsing signals that describe different
// aspects of the SAME node (e.g. the held-variant producer emits one signal per
// variant, all targeting the same conflict id) — those keep their per-line
// detail. The collapse is meant for "same issue, different nodes" only.
func isCollapsible(grp signalGroup) bool {
	if len(grp.signals) < 2 {
		return false
	}
	seen := map[string]struct{}{}
	for _, s := range grp.signals {
		if _, ok := seen[s.Target]; ok {
			return false
		}
		seen[s.Target] = struct{}{}
	}
	return true
}

func priorityLabel(p int) string {
	labels := map[int]string{
		0: "REFLECTION",
		1: "STRUCTURE",
		2: "DRIFT_FALLOUT",
		3: "CONFLICT_STALLED",
		4: "OPEN_ITEM",
		5: "LATENT_CONNECTOR",
		6: "PENDING_PROPOSAL",
		7: "ADVISORY",
	}
	if l, ok := labels[p]; ok {
		return l
	}
	return "UNKNOWN"
}

func joinLines(lines []string) string {
	return strings.Join(lines, "\n")
}

// readingBand renders where reading is owed as a short band under what-now:
// the atoms nobody has read, the readings that went stale, and the readings
// that found the phrase and the code apart. It is live (the authored source
// and the mark store), outside the diagnosis: these lines are not signals and
// never enter the generated documents. Empty when nothing is owed.
func readingBand(s mirror.Survey, domainDir string) string {
	if !s.Owed() && !s.AcceptanceOwed() {
		return ""
	}
	var lines []string
	if n := len(s.Unread); n > 0 {
		lines = append(lines, fmt.Sprintf("[reading] %d of %d atom(s) unread: %s", n, s.Atoms, shortIDList(s.Unread)))
	}
	if n := len(s.Stale); n > 0 {
		lines = append(lines, fmt.Sprintf("[reading] %d stale since read: %s", n, shortIDList(s.Stale)))
	}
	if n := len(s.Questions); n > 0 {
		ids := make([]string, 0, n)
		for _, q := range s.Questions {
			ids = append(ids, q.RequirementID+" ("+q.Verdict+")")
		}
		lines = append(lines, fmt.Sprintf("[reading] %d to ask the analyst: %s", n, shortIDList(ids)))
	}
	if n := len(s.Unreadable); n > 0 {
		ids := make([]string, 0, n)
		for _, q := range s.Unreadable {
			ids = append(ids, q.RequirementID)
		}
		lines = append(lines, fmt.Sprintf("[reading] %d cannot be fingerprinted: %s", n, shortIDList(ids)))
	}
	if n := len(s.Unaccepted); n > 0 {
		lines = append(lines, fmt.Sprintf("[acceptance] %d of %d atom(s) not accepted by the analyst: %s", n, s.Atoms, shortIDList(s.Unaccepted)))
	}
	if n := len(s.AcceptedChanged); n > 0 {
		lines = append(lines, fmt.Sprintf("[acceptance] %d changed since accepted — show again: %s", n, shortIDList(s.AcceptedChanged)))
	}
	lines = append(lines, fmt.Sprintf("[reading] live, outside the diagnosis — `hotam mirror todo --domain %s`", domainDir))
	return strings.Join(lines, "\n")
}

// shortIDList joins ids, naming at most maxCollapsedIDs of them.
func shortIDList(ids []string) string {
	if len(ids) <= maxCollapsedIDs {
		return strings.Join(ids, ", ")
	}
	return fmt.Sprintf("%s (and %d more)", strings.Join(ids[:maxCollapsedIDs], ", "), len(ids)-maxCollapsedIDs)
}

// shownPath is path relative to the working directory when it lies under it,
// so a suggested command reads as the operator would type it.
func shownPath(path string) string {
	wd, err := os.Getwd()
	if err != nil {
		return path
	}
	rel, err := filepath.Rel(wd, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return path
	}
	return filepath.ToSlash(rel)
}
