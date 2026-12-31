package generator

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/PHPCraftdream/HotamSpec/internal/localization"
	"github.com/PHPCraftdream/HotamSpec/internal/methodology"
)

// internalPkgParenRE matches a parenthetical clause that points at one or more
// framework-internal Go package paths — e.g. " (internal/diagnose)" or
// " (internal/proposal + internal/generator + internal/invariants)" or
// " (internal/query.Brief)". These pointers are meaningful inside the
// framework's own source tree but are dead-end references for an external
// consumer who only has the installed `hotam` binary (no `internal/` tree
// exists in their project). The leading space is part of the match so the
// punctuation that followed the parenthetical — a colon, semicolon, comma, or
// sentence period — lands cleanly against the preceding word after removal:
// "proposals (internal/proposal):" -> "proposals:", "graph (internal/x);" ->
// "graph;". Applied ONLY at render time under the consumer profile; the
// registry's Purpose text (internal/methodology/tools_data.go) stays the single
// source of truth for both profiles.
var internalPkgParenRE = regexp.MustCompile(` \(internal/[^)]*\)`)

// stripInternalPkgRefs removes every "(internal/...)" parenthetical package
// pointer from a Purpose/Canon string, returning grammatically clean prose
// (no double spaces, no dangling punctuation). regexp.Regexp.ReplaceAllString
// is safe for concurrent use, so this helper may be called from parallel
// goroutines (BuildToolDocs renders tools concurrently).
func stripInternalPkgRefs(s string) string {
	return internalPkgParenRE.ReplaceAllString(s, "")
}

// BuildToolDocs renders one Markdown doc per tool. Each tool's content is a
// pure function of that tool's own fields (read only, no shared mutable
// state), so the renders run concurrently — same indexed-slice-then-merge
// shape as invariants.AllViolations — while the final map assembly stays
// single-threaded (concurrent map writes are not safe in Go even when keys
// are disjoint).
//
// consumer selects the output profile (loader.GenProfileConsumer when true).
// Under consumer the "(internal/...)" package pointers are stripped from the
// Purpose text (stripInternalPkgRefs). A Planned tool has no page: it would
// document a command that does not exist; the index lists them.
func BuildToolDocs(consumer bool) map[string]string {
	docs, _ := BuildToolDocsLocalized("", consumer)
	return docs
}

// BuildToolDocsLocalized renders each methodology tool with one explicit
// locale. It preflights all translations before starting renderer goroutines,
// so a missing key cannot escape as an untyped goroutine panic.
func BuildToolDocsLocalized(language string, consumer bool) (map[string]string, error) {
	tools := implementedTools()
	banner, err := localization.Lookup(language, Banner)
	if err != nil {
		return nil, err
	}
	statusHeading, err := localization.Lookup(language, "## Status")
	if err != nil {
		return nil, err
	}
	canonHeading, err := localization.Lookup(language, "## Canon")
	if err != nil {
		return nil, err
	}
	purposeHeading, err := localization.Lookup(language, "## Purpose")
	if err != nil {
		return nil, err
	}
	implementedBadge, err := localization.Lookup(language, "[IMPLEMENTED]")
	if err != nil {
		return nil, err
	}
	implementedLine, err := localization.Lookup(language, "Implemented — this is a real `hotam` CLI subcommand; running it does something.")
	if err != nil {
		return nil, err
	}

	purposes := make([]string, len(tools))
	for i, tool := range tools {
		purpose, err := localization.Lookup(language, tool.Purpose)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", tool.Command, err)
		}
		if consumer {
			purpose = stripInternalPkgRefs(purpose)
		}
		purposes[i] = purpose
	}
	keys := make([]string, len(tools))
	contents := make([]string, len(tools))
	var wg sync.WaitGroup
	for i, tool := range tools {
		wg.Add(1)
		go func(index int, entry methodology.Tool, purpose string) {
			defer wg.Done()
			lines := []string{
				banner,
				"",
				"# " + entry.Command + " " + implementedBadge,
				"",
				statusHeading,
				"",
				implementedLine,
				"",
				canonHeading,
				"",
				entry.Canon,
				"",
				purposeHeading,
				"",
			}
			if entry.Usage != "" {
				lines = append(lines, "`hotam "+entry.Usage+"`", "")
			}
			lines = append(lines, purpose)
			keys[index] = entry.Command
			contents[index] = strings.TrimRight(strings.Join(lines, "\n"), " \t\r\n") + "\n"
		}(i, tool, purposes[i])
	}
	wg.Wait()
	out := make(map[string]string, len(tools))
	for i, key := range keys {
		out[key] = contents[i]
	}
	return out, nil
}

func implementedTools() []methodology.Tool {
	return slices.DeleteFunc(slices.Clone(methodology.Tools.All()), func(t methodology.Tool) bool {
		return t.Status != methodology.Implemented
	})
}

// BuildToolDocsIndex renders framework/tools/INDEX.md: the real commands, each
// linked to its page, and the Planned names, which have none. consumer drops
// references to the framework's own source files.
func BuildToolDocsIndex(consumer bool) string {
	doc, _ := BuildToolDocsIndexLocalized("", consumer, func(command string) string { return command + ".md" })
	return doc
}

// BuildToolDocsIndexLocalized renders the registry navigation page for one
// explicit locale, returning a typed refusal if any fixed template is absent.
func BuildToolDocsIndexLocalized(language string, consumer bool, page func(command string) string) (doc string, err error) {
	err = localization.SafeRender(func() error {
		doc = buildToolDocsIndex(language, consumer, page)
		return nil
	})
	return doc, err
}

func buildToolDocsIndex(language string, consumer bool, page func(command string) string) string {
	tools := methodology.Tools.All()
	sorted := make([]methodology.Tool, len(tools))
	copy(sorted, tools)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Command < sorted[j].Command })

	var implemented, planned []methodology.Tool
	for _, t := range sorted {
		if t.Status == methodology.Implemented {
			implemented = append(implemented, t)
		} else {
			planned = append(planned, t)
		}
	}

	lines := []string{
		localization.Text(language, Banner),
		"",
		localization.Text(language, "# Tool docs index"),
		"",
		localization.Text(language, "%d tools registered — **%d Implemented** (real `hotam` CLI subcommands) · **%d Planned** (methodology surface only; no Go command exists yet).", len(sorted), len(implemented), len(planned)),
		"",
		localization.Text(language, "This index splits the tool registry so a browser of `framework/tools/` can tell at a glance which entries are real commands versus aspirational methodology surface. The root crystal's Tool reference block (`EMBEDDED-TOOLS`) collapses the Planned tools into a one-line summary; each command below has its own page with usage and purpose."),
		"",
		localization.Text(language, "## Implemented (real commands)"),
		"",
		localization.Text(language, "These %d are real `hotam` CLI subcommands wired in `cmd/hotam/main.go` — running them does something.", len(implemented)),
		"",
	}
	for _, t := range implemented {
		displayName := strings.ReplaceAll(t.Command, "_", "-")
		desc := localization.Text(language, t.Purpose)
		if consumer {
			desc = stripInternalPkgRefs(desc)
		}
		lines = append(lines, localization.Text(language, "- [`hotam %s`](%s) — %s", displayName, page(t.Command), desc))
	}

	lines = append(lines, "", localization.Text(language, "## Planned (methodology surface only — no command exists)"), "")
	if len(planned) == 0 {
		lines = append(lines, localization.Text(language, "_(none — all registered tools are implemented.)_"))
	} else {
		if consumer {
			lines = append(lines, localization.Text(language, "These %d are registered in the methodology registry as future-work surface (see `hotam -h` / `hotam status` for the real command set). Invoking any of them as `hotam <name>` fails with \"unknown command\".", len(planned)))
		} else {
			lines = append(lines, localization.Text(language, "These %d are registered in the methodology registry (`internal/methodology/tools_data.go`) as future-work surface. Invoking any of them as `hotam <name>` fails with \"unknown command\".", len(planned)))
		}
		lines = append(lines, "")
		for _, t := range planned {
			displayName := strings.ReplaceAll(t.Command, "_", "-")
			desc := localization.Text(language, t.Purpose)
			lines = append(lines, localization.Text(language, "- `hotam %s` — %s", displayName, desc))

		}
	}
	return strings.TrimRight(strings.Join(lines, "\n"), " \t\r\n") + "\n"
}
