package invariants

import (
	"github.com/PHPCraftdream/HotamSpec/internal/methodology"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// The comparison needs the renderers, so cmd/hotam wires it in
// (gen_docs_current_wiring.go); this package cannot import internal/generator.
func checkGenDocsCurrentUnwired(*ontology.Graph, []Violation) []Violation { return nil }

var _ = All.MustRegister("check_gen_docs_current", Invariant{
	Name:                     "check_gen_docs_current",
	ComparesOnDiskProjection: true,
	Canon:                    methodology.Domain,
	Claim:                    "every committed graph-derived document of a single-language domain that no narrower check judges (docs/gen/*.md, thinking pages, docs/gen/graph.json, the shared framework/ pages) is byte-identical to what `hotam gen-spec` writes now.",
	Rule:                     "IF Graph.Languages is empty, each such file that exists MUST equal the gen-spec rendering of the current graph. An absent file, a hand-written framework/ file and a framework/ a sibling domain writes in another language are not judged. SPEC, live-state.md, AGENT-CONTEXT.md, ENGINE-VERSION.md and the boot crystals belong to their own checks.",
	Why:                      "Audit 2026-12-24 (P2): most documents of a single-language domain had no freshness check, so a stale or hand-edited REQUIREMENTS.md passed `hotam all-violations`. The comparison renders with the same functions gen-spec writes with, so the two cannot drift apart.",
	PostProcessCheck:         checkGenDocsCurrentUnwired,
})
