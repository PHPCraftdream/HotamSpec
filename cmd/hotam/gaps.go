package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/PHPCraftdream/HotamSpec/internal/gaps"
	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/selfspec"
)

const gapsUsage = `hotam gaps — read atoms at a glance and see what their examples leave out

For each atom requirement it prints one card: the claim, the method with its
phrase, the helpers it calls, the examples a fresh run recorded, and hints:

  uncovered    a line of the atom or of a helper that no example reaches
  one-answer   a yes/no (or error) atom whose examples all give the same answer
  boundary     a threshold on a field without examples on both sides of the edge
  enum-unseen  a value of an enumeration the atom reads that no example uses
  no-input     a rule case that does not show what went in (hotamspec.WithInput)
  no-examples  an atom its verifying tests never call through hotamspec
  example-as-law  a claim that reads as a law but was seen only on example objects

Hints are advisory: they never block and never decide. A missing business value
(a limit, a deadline, a rounding rule) is a question for the analyst, not a
number to invent.

With --model it prints instead the model map: for each type, its fields and the
atoms that read them, and the holes of that structure:

  field-unread         a field no atom reads: a rule is missing, or the field is not needed
  state-unreached      a state value no rule leads into and no example starts from
  operation-unguarded  a method that returns a changed object with no case where it is refused
  shared-state         an object in one state that several tests write out: build it in one function

Usage:
  hotam gaps [<requirement-id>...] [--changed] [--json] [--domain <path>]
  hotam gaps --model [--json] [--domain <path>]

With ids, only those atoms. With --changed, the atoms whose method, helpers or
verifying test file differ from git HEAD. With neither, every atom; the text
output then prints full cards only for atoms that have hints.
`

func printGapsUsage() { fmt.Print(gapsUsage) }

func cmdGaps(args []string) error {
	for _, a := range args {
		if a == "-h" || a == "--help" {
			printGapsUsage()
			return nil
		}
	}
	fs := newFlagSet("gaps")
	domain := fs.String("domain", "", "domain directory (default: "+defaultDomainRel+")")
	changed := fs.Bool("changed", false, "read only the atoms whose files differ from git HEAD")
	model := fs.Bool("model", false, "print the model map (types, fields, the atoms that read them) and its structure gaps instead of cards")
	asJSON := fs.Bool("json", false, "emit machine-readable JSON")
	var ids []string
	for {
		if err := parseCommandFlags(fs, args, anyArgs); err != nil {
			return err
		}
		if fs.NArg() == 0 {
			break
		}
		ids = append(ids, fs.Arg(0))
		args = fs.Args()[1:]
	}
	for _, id := range ids {
		if strings.ContainsAny(id, "/\\") {
			return fmt.Errorf("unexpected argument %q: a requirement id has no path separator; to choose a domain pass --domain <path>", id)
		}
	}
	if *changed && len(ids) > 0 {
		return fmt.Errorf("hotam gaps: pass requirement ids or --changed, not both")
	}
	if *model && (*changed || len(ids) > 0) {
		return fmt.Errorf("hotam gaps: --model maps the whole domain; it takes no ids and no --changed")
	}
	domainDir, err := resolveDomain(*domain)
	if err != nil {
		return err
	}
	g, err := loadDomainGraph(domainDir)
	if err != nil {
		return err
	}
	if *model {
		mm, err := gaps.BuildModelMap(g)
		if err != nil {
			return err
		}
		if *asJSON {
			data, err := json.MarshalIndent(mm, "", "  ")
			if err != nil {
				return err
			}
			fmt.Println(string(data))
			return nil
		}
		fmt.Print(renderModelMap(mm, g.SelfExecutingAtoms))
		return nil
	}
	opts := gaps.Options{IDs: ids}
	if *changed {
		files, err := changedFiles(domainDir)
		if err != nil {
			return err
		}
		opts.Changed = func(abs string) bool { return files[filepath.Clean(abs)] }
	}
	g, unsynced := withUnsyncedAtoms(g)
	rep, err := gaps.Collect(g, opts)
	if err != nil {
		return err
	}
	rep.Notes = append(rep.Notes, unsynced...)
	if *asJSON {
		data, err := json.MarshalIndent(rep, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}
	fmt.Print(renderGaps(rep, len(ids) > 0 || *changed))
	return nil
}

// withUnsyncedAtoms adds the requirements the code declares and graph.json
// does not hold yet, so a new rule is read before it is synced.
func withUnsyncedAtoms(g *ontology.Graph) (*ontology.Graph, []gaps.Note) {
	if !g.SelfExecutingAtoms {
		return g, nil
	}
	view, _, err := invariants.InvocationExecutionSnapshot(g)
	defer func() { _ = invariants.CloseInvocation(view) }()
	var projected *ontology.Graph
	var report *selfspec.SyncReport
	if err == nil {
		projected, report, err = projectDomainSync(view)
	}
	if err != nil {
		reason, _, _ := strings.Cut(err.Error(), "\n")
		return g, []gaps.Note{{Text: "rules not synced yet could not be read, so only graph.json's are shown: " + reason}}
	}
	var added []string
	for _, entry := range report.Entries {
		if entry.Kind == selfspec.SyncKindAdded {
			added = append(added, entry.ID)
		}
	}
	if len(added) == 0 {
		return g, nil
	}
	out := *g
	out.Requirements = slices.Clone(g.Requirements)
	for _, r := range projected.Requirements {
		if slices.Contains(added, r.ID) {
			out.Requirements = append(out.Requirements, r)
		}
	}
	return &out, []gaps.Note{{Text: fmt.Sprintf("%s: not in graph.json yet (run `hotam %s`)", strings.Join(added, ", "), syncCommand(g))}}
}

func gitOutput(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	err := gate.RunBounded(cmd)
	return out.Bytes(), err
}

// changedFiles lists the files git reports as changed against HEAD, untracked
// included, as cleaned absolute paths.
func changedFiles(domainDir string) (map[string]bool, error) {
	top, err := gitOutput("-C", domainDir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("hotam gaps --changed: %s is not inside a git work tree", domainDir)
	}
	root := strings.TrimSpace(string(top))
	out, err := gitOutput("-C", root, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return nil, fmt.Errorf("hotam gaps --changed: git status: %w", err)
	}
	files := map[string]bool{}
	entries := strings.Split(string(out), "\x00")
	for i := 0; i < len(entries); i++ {
		e := entries[i]
		if len(e) < 4 {
			continue
		}
		files[filepath.Clean(filepath.Join(root, filepath.FromSlash(e[3:])))] = true
		if e[0] == 'R' || e[0] == 'C' {
			i++ // the rename's source path follows
		}
	}
	return files, nil
}

// logicHints are the hints about what the rule does; no-input is about how its
// examples read, so the text output folds it into one line unless asked for.
func logicHints(c gaps.Card) int {
	n := 0
	for _, h := range c.Hints {
		if h.Code != gaps.CodeNoInput {
			n++
		}
	}
	return n
}

func renderGaps(rep gaps.Report, full bool) string {
	var b strings.Builder
	clean, hints, bare := 0, 0, 0
	listed := map[string]string{} // hint already printed -> the card it is printed under
	for _, c := range rep.Cards {
		hints += logicHints(c)
		if len(c.Hints) > logicHints(c) {
			bare++
		}
		if !full && logicHints(c) == 0 && c.Problem == "" {
			clean++
			continue
		}
		renderCard(&b, c, full, listed)
	}
	for _, n := range rep.Notes {
		if n.ID != "" {
			fmt.Fprintf(&b, "%s: %s\n", n.ID, n.Text)
		} else {
			fmt.Fprintf(&b, "%s\n", n.Text)
		}
	}
	if len(rep.Cards) > 0 {
		fmt.Fprintf(&b, "%d atom(s) read, %d hint(s)", len(rep.Cards), hints)
		if clean > 0 {
			fmt.Fprintf(&b, "; %d atom(s) without hints not shown (name them to see their cards)", clean)
		}
		b.WriteString("\n")
		if bare > 0 && !full {
			fmt.Fprintf(&b, "no-input: the cases of %d atom(s) do not show what went in (hotamspec.WithInput); name an atom to see its count\n", bare)
		}
	} else if len(rep.Notes) == 0 {
		b.WriteString("no atom selected\n")
	}
	return b.String()
}

func renderCard(b *strings.Builder, c gaps.Card, full bool, listed map[string]string) {
	fmt.Fprintf(b, "%s\n  claim: %s\n  atom:  %s\n", c.ID, c.Claim, c.Atom)
	for _, line := range strings.Split(strings.TrimRight(c.Source, "\n"), "\n") {
		fmt.Fprintf(b, "    | %s\n", line)
	}
	for _, h := range c.Helpers {
		fmt.Fprintf(b, "  helper: %s\n", h)
	}
	fmt.Fprintf(b, "  examples (%d, from %s):\n", len(c.Examples), strings.Join(c.Tests, ", "))
	const maxExamples = 12
	for i, e := range c.Examples {
		if i == maxExamples {
			fmt.Fprintf(b, "    … %d more\n", len(c.Examples)-maxExamples)
			break
		}
		line := "    "
		if e.Case != "" {
			line += e.Case + ": "
		}
		if e.Input != "" {
			line += e.Input + " → "
		}
		line += e.Value
		if !e.Pass {
			line += "  [FAILS]"
		}
		b.WriteString(line + "\n")
	}
	for _, n := range c.Narratives {
		fmt.Fprintf(b, "  narrative: %s\n", n)
	}
	if c.Problem != "" {
		fmt.Fprintf(b, "  problem: %s\n", c.Problem)
	}
	shown := c.Hints
	if !full {
		shown = nil
		for _, h := range c.Hints {
			if h.Code != gaps.CodeNoInput {
				shown = append(shown, h)
			}
		}
	}
	if len(shown) == 0 {
		b.WriteString("  gaps: none found\n\n")
		return
	}
	b.WriteString("  gaps:\n")
	repeats := map[string]int{} // earlier card -> hints of this card already printed under it
	var order []string
	for _, h := range shown {
		key := h.Code + "\x00" + h.Ref + "\x00" + h.Text
		if first, ok := listed[key]; ok && h.Ref != "" {
			if repeats[first] == 0 {
				order = append(order, first)
			}
			repeats[first]++
			continue
		}
		listed[key] = c.ID
		if h.Ref != "" {
			fmt.Fprintf(b, "    %s %s — %s\n", h.Code, h.Ref, h.Text)
		} else {
			fmt.Fprintf(b, "    %s — %s\n", h.Code, h.Text)
		}
	}
	for _, first := range order {
		fmt.Fprintf(b, "    (and %d helper line(s) listed under %s)\n", repeats[first], first)
	}
	b.WriteString("\n")
}

func renderModelMap(mm gaps.ModelMap, atoms bool) string {
	var b strings.Builder
	if !atoms {
		return "hotam gaps reads self-executing atom domains only (manifest self_executing_atoms: true)\n"
	}
	for _, t := range mm.Types {
		fmt.Fprintf(&b, "%s  (%s)\n", t.Name, t.File)
		if len(t.Atoms) > 0 {
			fmt.Fprintf(&b, "  atoms: %s\n", joinCapped(t.Atoms, 6))
		}
		width := 0
		for _, f := range t.Fields {
			if n := len(f.Name) + 1 + len(f.Type); n > width {
				width = n
			}
		}
		for _, f := range t.Fields {
			label := f.Name + " " + f.Type
			reader := "read by no atom"
			if len(f.ReadBy) > 0 {
				reader = "← " + joinCapped(f.ReadBy, 4)
			}
			state := ""
			if f.IsState {
				state = " [state]"
			}
			fmt.Fprintf(&b, "  %-*s%s  %s\n", width, label, state, reader)
		}
		b.WriteString("\n")
	}
	if len(mm.Hints) == 0 {
		b.WriteString("structure gaps: none found\n")
		return b.String()
	}
	b.WriteString("structure gaps:\n")
	for _, h := range mm.Hints {
		if h.Ref != "" {
			fmt.Fprintf(&b, "  %s %s — %s\n", h.Code, h.Ref, h.Text)
		} else {
			fmt.Fprintf(&b, "  %s — %s\n", h.Code, h.Text)
		}
	}
	return b.String()
}

// joinCapped lists at most max items; --json has them all.
func joinCapped(items []string, max int) string {
	if len(items) <= max {
		return strings.Join(items, ", ")
	}
	return strings.Join(items[:max], ", ") + fmt.Sprintf(" +%d more", len(items)-max)
}
