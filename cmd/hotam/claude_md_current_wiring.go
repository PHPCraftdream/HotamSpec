package main

import (
	"fmt"
	"os"
	"time"

	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
	"github.com/PHPCraftdream/HotamSpec/internal/generator"
	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// This file wires the REAL check_domain_claude_md_current implementation
// into internal/invariants' registry, patching the honest-no-op placeholder
// internal/invariants/claude_md_current.go registers
// (checkDomainClaudeMDCurrentUnwired) via registry.Update — the SAME
// mechanism cmd/hotam/tool_wiring.go already uses to patch methodology.Tools'
// Run field from a nil placeholder. See claude_md_current.go's own package
// doc comment for the full architectural rationale (internal/invariants must
// never import internal/generator — a real, mechanically-verified import
// cycle — so the real comparison logic, which needs
// generator.RenderClaudeMDFromTemplateWithViolations AND this package's own
// resolveClaudeMDPath/repoRootForDomain/domainNameFromDir crystal-location
// logic, can only live here, where both are already reachable).
//
// init() order: Go guarantees internal/invariants' own init() (which
// registers the placeholder via claude_md_current.go's MustRegister call)
// runs before this package's init(), because cmd/hotam imports
// internal/invariants (dependency inits run first) — so
// invariants.All.Update below always finds an existing entry to patch.
func init() {
	invariants.All.Update("check_domain_claude_md_current", *withCheckDomainClaudeMDCurrent(mustGetInvariant("check_domain_claude_md_current")))
}

// mustGetInvariant fetches the already-registered placeholder Invariant by
// name, panicking (a wiring bug, not a runtime condition) if it is missing —
// mirrors tool_wiring.go's wireToolRun's identical "no such registered X"
// panic shape.
func mustGetInvariant(name string) invariants.Invariant {
	inv, ok := invariants.All.Get(name)
	if !ok {
		panic("claude_md_current_wiring: no such registered invariant " + name)
	}
	return *inv
}

// withCheckDomainClaudeMDCurrent returns a copy of inv with its
// PostProcessCheck field patched to the real implementation
// (checkDomainClaudeMDCurrentReal), leaving every other field (Name, Canon,
// Claim, Rule, Why, ComparesOnDiskProjection) exactly as
// internal/invariants/claude_md_current.go declared them.
func withCheckDomainClaudeMDCurrent(inv invariants.Invariant) *invariants.Invariant {
	inv.PostProcessCheck = func(g *ontology.Graph, prior []invariants.Violation) []invariants.Violation {
		return checkDomainClaudeMDCurrentReal(g, prior, time.Now().Format("2006-01-02"))
	}
	// AsOf variant: AllViolationsAsOf (land/sync-self/sync-domain's post-write
	// check) threads the command's own --today through, so the fresh render is
	// computed AS OF the same date genSpec just wrote the crystal with —
	// otherwise a pinned past --today reports the just-written file as stale
	// whenever date-dependent lines (freshness/overdue pulse signals) differ.
	inv.PostProcessCheckAsOf = checkDomainClaudeMDCurrentReal
	return &inv
}

// checkDomainClaudeMDCurrentReal is the real check_domain_claude_md_current
// logic: IF a domain's resolved crystal path (the SAME resolution
// `hotam land`/`hotam gen-spec` already use — resolveClaudeMDPath with no
// explicit override) carries a committed CLAUDE.md, its GENERATED portion
// (everything up to and including generator.DurableNotesMarkerLine) must be
// byte-identical to a fresh render computed via
// generator.RenderClaudeMDFromTemplateWithViolations, fed the
// publication-flavored violation snapshot (invariants.
// PublicationViolationsFromPhaseOne of priorViolations — this AllViolations
// pass's own phase-1 result filtered to the SAME flavor genSpec threads into
// the written file; see internal/invariants/publication_snapshot.go for why
// every comparative render must use that one flavor selector, and
// internal/invariants/invariant.go's PostProcessCheck doc comment for why
// this avoids recursing back into AllViolations for the same graph). Content
// after the marker line (the operator's own durable notes) is never read for
// comparison — see splitGeneratedPart's own doc comment.
//
// HONEST NO-OPs (mirrors check_spec_md_current's own opt-in-when-absent
// shape, internal/invariants/spec_md_current.go):
//   - g.DomainDir == "": an in-memory fixture graph never loaded via
//     loader.LoadGraph — no on-disk domain to check against at all.
//   - resolveClaudeMDPath resolves to "": the project has not adopted the
//     crystal convention (no root CLAUDE.md, no .hotam-spec-project marker) —
//     see resolveClaudeMDPath/crystalConventionExists's own doc comments.
//   - the resolved path does not exist on disk: this domain's project HAS
//     adopted the convention in general, but this specific domain has never
//     had its crystal generated yet (a fresh `hotam init-project` before the
//     first `hotam gen-spec --claude-md` run, for example) — nothing to be
//     stale YET, distinct from check_spec_md_current's F3 special case (a
//     discipline:full domain's SPEC.md absence IS a violation because
//     discipline:full is an explicit one-way promise); CLAUDE.md carries no
//     equivalent opt-in flag a domain could have declared and then violated
//     by omission, so absence here stays a plain no-op regardless of
//     discipline.
//   - the committed file has no generator.DurableNotesMarkerLine at all: not
//     a template-shaped file (e.g. a hand-authored README some project
//     already had at that path before ever adopting `hotam gen-spec
//     --claude-md`) — comparing it against a generated template would be
//     comparing two unrelated things, not detecting staleness.
func checkDomainClaudeMDCurrentReal(g *ontology.Graph, priorViolations []invariants.Violation, today string) []invariants.Violation {
	if g.DomainDir == "" {
		return nil
	}

	// Explicit language configurations compare default and additional boot
	// views through check_language_outputs_current; this legacy renderer has
	// no locale context and must not judge those files.
	if len(g.Languages) > 0 {
		return nil
	}
	claudeMDPath := resolveClaudeMDPath(g.DomainDir, "")
	if claudeMDPath == "" {
		return nil
	}
	// The group gen-spec writes one text to; a missing or hand-written file
	// (no marker line) is not judged.
	var out []invariants.Violation
	committed := make(map[string]string)
	var paths []string
	for _, path := range crystalGroup(claudeMDPath) {
		content, err := fsio.ReadText(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			out = append(out, invariants.Violation{
				Check:   "check_domain_claude_md_current",
				ID:      g.DomainDir,
				Message: fmt.Sprintf("could not read %s: %v", path, err),
			})
			continue
		}
		if generated, _, ok := generator.SplitAtDurableNotesMarker(string(content)); ok {
			committed[path] = generated
			paths = append(paths, path)
		}
	}
	if len(paths) == 0 {
		return out
	}

	// Render as of the date the domain's gen-spec run stamped (see
	// domainGenerationDate).
	if date, ok := domainGenerationDate(g.DomainDir); ok {
		today = date
	}

	// claudeMDPath exists, so DOMAIN-MAP's self-entry is rendered as written
	// by gen-spec (see renderDomainMapBlockWithViolations).
	pr, err := publishedProjection(g, claudeMDPath, today, priorViolations)
	var fresh string
	if err == nil {
		fresh, err = pr.crystalText("", claudeMDPath)
	}
	if err != nil {
		return append(out, invariants.Violation{
			Check:   "check_domain_claude_md_current",
			ID:      g.DomainDir,
			Message: fmt.Sprintf("could not compute a fresh render of %s to compare against: %v", claudeMDPath, err),
		})
	}
	freshGenerated, _, freshOK := generator.SplitAtDurableNotesMarker(fresh)
	if !freshOK {
		// Should be unreachable -- every template this package renders
		// carries generator.DurableNotesMarkerLine by construction. Surfaced
		// as a violation (not a panic) so a future template change that
		// somehow drops the marker is caught as data, not a crash.
		return append(out, invariants.Violation{
			Check:   "check_domain_claude_md_current",
			ID:      g.DomainDir,
			Message: "a fresh render of this domain's CLAUDE.md carries no durable-notes marker line at all -- this is an engine bug, not a domain problem; report it",
		})
	}

	for _, path := range paths {
		if committed[path] == freshGenerated {
			continue
		}
		out = append(out, invariants.Violation{
			Check: "check_domain_claude_md_current",
			ID:    g.DomainDir,
			Message: fmt.Sprintf(
				"%s's generated portion (everything up to and including the durable-notes marker line) does not match "+
					"what a fresh `hotam gen-spec --claude-md` run produces right now -- it is either stale (the domain's "+
					"graph, requirements, or debt/pulse state changed since the crystal was last regenerated) or was "+
					"edited by hand despite its own do-not-edit banner; content BELOW the marker line (durable notes) is "+
					"never compared and is safe. Re-run `hotam gen-spec --domain %s --claude-md %s` to regenerate it.",
				path, g.DomainDir, claudeMDPath),
		})
	}
	return out
}
