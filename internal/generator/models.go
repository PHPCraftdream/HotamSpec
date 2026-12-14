// models.go renders docs/gen/MODELS.md: the generated navigational overview
// PLAN-authored-spec-discipline.md §7 names for a domain's authored object
// model -- "обзор authored-моделей (структуры/поля/методы/инварианты,
// извлечённые из spec/model через go/ast)". It exists so an agent or human
// can see, at a glance, WHAT objects a domain's hand-written spec/ tree
// declares -- their fields, their methods, and their typed sentinel errors
// -- without opening every file under spec/model by hand.
//
// LAYERING (W2.4): the AST model SCAN itself (which files to parse, how to
// extract objects/fields/methods, the vendored/generated-file exclusion)
// moved to internal/gate/model_scan.go -- see that file's own LAYERING doc comment
// for the full reasoning (same W2.3 spec_build.go precedent: the scan is
// shared with internal/invariants' new check_model_complete gate, W2.4, and
// internal/invariants must never import internal/generator). This file now
// holds ONLY the RENDERING of MODELS.md plus the public count wrapper
// (ScanModelLayerCounts) coverage.go consumes: thin type aliases over
// gate's scan types and a thin re-export of IsVendoredRecorderFile (kept so
// internal/generator's own models_vendor_exclusion_test.go, package
// generator, can still call it by its lowercase name without reaching
// across the package boundary). Behavior is byte-identical to before the
// move -- internal/generator/models_vendor_exclusion_test.go and
// byteidentical_test.go's MODELS.md golden are the mechanical proof.
//
// This file is read-only over both the graph and the filesystem: it renders
// what gate.ScanAuthoredModels inventories. It never executes, type-checks,
// or mutates anything it reads, and it is not an enforcement gate -- that
// role belongs to the mechanical checks in internal/invariants; this doc is
// display-only.
package generator

import (
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// The scan-inventory types are thin aliases over gate's exported types so
// BuildModels's rendering body (and any in-package caller) reads the exact
// same shape the scan produces, with zero conversion at the call site. They
// stay lowercase to preserve this file's pre-move public surface (no
// external package referenced them; only BuildModels/ScanModelLayerCounts
// are part of generator's public API).
type modelObject = gate.ModelObject
type modelField = gate.ModelField
type modelMethod = gate.ModelMethod
type modelInterfaceMethod = gate.ModelInterfaceMethod
type modelConst = gate.ModelConst
type modelError = gate.ModelError
type modelFunc = gate.ModelFunc
type modelFile = gate.ModelFile

// isVendoredRecorderFile re-exports gate.IsGeneratedOrVendoredFile under the
// lowercase name internal/generator/models_vendor_exclusion_test.go already
// calls it by (that test is package generator, so it reaches unexported
// names directly -- the rename keeps the test unchanged). The canonical,
// shared implementation lives in gate (single choke point both generator
// and invariants funnel through, now recognizing every known
// vendored/generated banner -- recorder, ontology mirror, registrydump
// scaffold -- not only the recorder); this wrapper is a zero-cost
// re-export, not a second copy.
func isVendoredRecorderFile(path string) bool {
	return gate.IsGeneratedOrVendoredFile(path)
}

// BuildModels renders docs/gen/MODELS.md: an object model overview --
// objects (structs/types) -> their fields -> their methods -> their typed
// sentinel errors -- extracted via go/ast from a domain's authored spec/
// tree (PLAN-authored-spec-discipline.md §7).
//
// Source selection differs by domain kind:
//
//   - An ORDINARY (non-self-hosting) domain is scanned by walking
//     SpecRootForGraph(g)/spec/ on disk (the domain's own authored model
//     code, e.g. domains/prat/spec/model/*.go) -- every *.go file under
//     spec/ EXCEPT *_test.go.
//   - A SELF-HOSTING domain (g.SelfHosting == true, e.g. hotam-spec-self)
//     has no authored spec/ tree of its own -- its "code" IS the engine.
//     Dumping the whole internal/ tree would bury the navigation value this
//     doc exists for, so only the FILES NAMED BY implemented_by/verified_by
//     entries on this domain's own requirements are parsed -- a focused
//     slice of engine types the discipline itself points at, resolved
//     against gate.SpecRootForGraph(g) exactly as the mechanical gate does.
//
// Output is fully deterministic (files, objects, fields, methods, and
// errors are all sorted) so re-running against an unchanged spec/ tree
// yields byte-identical output.
// ModelsMDHasContent reports whether MODELS.md carries real authored content
// for this domain — i.e. whether the SAME go/ast scan BuildModels uses
// (gate.ScanAuthoredModels) finds at least one authored file. When false,
// genSpec withholds MODELS.md from the docs/gen/ write set entirely (the same
// conditional-write pattern DECISIONS.md/ENTITIES.md already use), because a
// domain with no authored spec/ model files has nothing to show but the
// "nothing found yet" template — pure noise for a young domain.
func ModelsMDHasContent(g *ontology.Graph) bool {
	files, err := gate.ScanAuthoredModels(g)
	if err != nil {
		return false
	}
	return len(files) > 0
}

func BuildModels(g *ontology.Graph) string {
	lines := docHeaderLines("MODELS", g)
	lines = append(lines, serviceText(g, "# MODELS.md — authored object model overview (Hotam-Spec)"))
	lines = append(lines, "")
	lines = append(lines,
		serviceText(g, "Generated by parsing this domain's authored `spec/` tree with `go/ast` (PLAN-authored-spec-discipline.md §7): objects (structs/types), their fields, their methods, and their typed sentinel errors, in general -> specific order. Read-only overview -- it does not execute or type-check the source, only inventories declarations."))
	lines = append(lines, "")

	if g.IsEmpty() {
		lines = append(lines, localizedEmptyNotice(g))
		lines = append(lines, "")
		return strings.TrimRight(strings.Join(lines, "\n"), " \t\r\n") + "\n"
	}

	files, scanErr := gate.ScanAuthoredModels(g)

	if scanErr != nil {
		lines = append(lines, "_MODELS.md could not be generated: "+scanErr.Error()+"_")
		lines = append(lines, "")
		return strings.TrimRight(strings.Join(lines, "\n"), " \t\r\n") + "\n"
	}

	if len(files) == 0 {
		if g.SelfHosting {
			lines = append(lines, serviceText(g, "_No requirement in this domain names an `implemented_by`/`verified_by` engine file yet -- the self-hosting object-model slice (PLAN-authored-spec-discipline.md §9) has nothing to show until authored links exist._"))
		} else {
			lines = append(lines, serviceText(g, "_No authored `spec/` model files found for this domain yet (PLAN-authored-spec-discipline.md §3/§8 step 3) -- this doc will populate once `spec/model/*.go` exists._"))
		}
		lines = append(lines, "")
		return strings.TrimRight(strings.Join(lines, "\n"), " \t\r\n") + "\n"
	}

	totalObjects, totalErrors, totalFuncs := 0, 0, 0
	for _, f := range files {
		totalObjects += len(f.Objects)
		totalErrors += len(f.Errors)
		totalFuncs += len(f.Funcs)
	}
	lines = append(lines,
		serviceText(g, "**%d file(s) scanned; %d object(s); %d top-level function(s); %d typed error(s).**", len(files), totalObjects, totalFuncs, totalErrors))
	lines = append(lines, "")
	lines = append(lines, "---")
	lines = append(lines, "")

	for _, f := range files {
		lines = append(lines, "## `"+f.RelPath+"`")
		lines = append(lines, "")
		if f.Pkg != "" {
			lines = append(lines, serviceText(g, "package")+" `"+f.Pkg+"`")
			lines = append(lines, "")
		}

		if len(f.Objects) == 0 && len(f.Errors) == 0 && len(f.Funcs) == 0 && len(f.Consts) == 0 {
			lines = append(lines, serviceText(g, "_No exported objects, functions, constants, or typed errors in this file._"))
			lines = append(lines, "")
			continue
		}

		for _, obj := range f.Objects {
			lines = append(lines, "### `"+obj.Name+"` ("+modelKindHeadingSuffix(obj)+")")
			lines = append(lines, "")
			if obj.Doc != "" {
				lines = append(lines, Cell(modelDoc(g, obj.Doc)))
				lines = append(lines, "")
			}
			if len(obj.Fields) > 0 {
				lines = append(lines, serviceText(g, "**Fields:**"))
				lines = append(lines, "")
				lines = append(lines, serviceText(g, "| field | type | tag | doc |"))
				lines = append(lines, "|---|---|---|---|")
				for _, fld := range obj.Fields {
					tagCell := ""
					if fld.Tag != "" {
						tagCell = "`" + fld.Tag + "`"
					}
					lines = append(lines, "| `"+fld.Name+"` | `"+fld.Typ+"` | "+tagCell+" | "+Cell(modelDoc(g, fld.Doc))+" |")
				}
				lines = append(lines, "")
			}
			if len(obj.InterfaceMethods) > 0 {
				lines = append(lines, serviceText(g, "**Interface methods:**"))
				lines = append(lines, "")
				for _, im := range obj.InterfaceMethods {
					if im.Embedded != "" {
						lines = append(lines, "- embeds `"+im.Embedded+"`")
					} else {
						lines = append(lines, "- `"+im.Signature+"`")
					}
					if im.Doc != "" {
						lines = append(lines, "  "+Cell(modelDoc(g, im.Doc)))
					}
				}
				lines = append(lines, "")
			}
			if len(obj.Methods) > 0 {
				lines = append(lines, serviceText(g, "**Methods:**"))
				lines = append(lines, "")
				for _, m := range obj.Methods {
					lines = append(lines, "- `"+m.Signature+"`")
					if m.Doc != "" {
						lines = append(lines, "  "+Cell(modelDoc(g, m.Doc)))
					}
				}
				lines = append(lines, "")
			}
			if len(obj.Consts) > 0 {
				lines = append(lines, serviceText(g, "**Values:**"))
				lines = append(lines, "")
				lines = append(lines, serviceText(g, "| name | value | doc |"))
				lines = append(lines, "|---|---|---|")
				for _, c := range obj.Consts {
					lines = append(lines, "| `"+c.Name+"` | `"+c.Value+"` | "+Cell(modelDoc(g, c.Doc))+" |")
				}
				lines = append(lines, "")
			}
		}

		if len(f.Funcs) > 0 {
			lines = append(lines, serviceText(g, "**Functions:**"))
			lines = append(lines, "")
			for _, fn := range f.Funcs {
				lines = append(lines, "- `"+fn.Signature+"`")
				if fn.Doc != "" {
					lines = append(lines, "  "+Cell(modelDoc(g, fn.Doc)))
				}
			}
			lines = append(lines, "")
		}

		if len(f.Consts) > 0 {
			lines = append(lines, serviceText(g, "**Constants:**"))
			lines = append(lines, "")
			lines = append(lines, serviceText(g, "| name | type | value | doc |"))
			lines = append(lines, "|---|---|---|---|")
			for _, c := range f.Consts {
				typCell := ""
				if c.Typ != "" {
					typCell = "`" + c.Typ + "`"
				}
				lines = append(lines, "| `"+c.Name+"` | "+typCell+" | `"+c.Value+"` | "+Cell(modelDoc(g, c.Doc))+" |")
			}
			lines = append(lines, "")
		}

		if len(f.Errors) > 0 {
			lines = append(lines, serviceText(g, "**Typed errors:**"))
			lines = append(lines, "")
			lines = append(lines, serviceText(g, "| name | doc |"))
			lines = append(lines, "|---|---|")
			for _, e := range f.Errors {
				lines = append(lines, "| `"+e.Name+"` | "+Cell(modelDoc(g, e.Doc))+" |")
			}
			lines = append(lines, "")
		}
	}

	return strings.TrimRight(strings.Join(lines, "\n"), " \t\r\n") + "\n"
}

// ModelLayerCounts is the structural inventory COVERAGE.md (§4's layer
// progression: models -> fields -> methods -> tests) reads from the SAME
// go/ast scan BuildModels performs (now gate.ScanAuthoredModels), so the two
// projections never disagree about how many objects/fields/methods a
// domain's authored spec/ tree declares. Purely a count -- no rendering
// concern lives here.
type ModelLayerCounts struct {
	Files   int
	Objects int
	Fields  int
	Methods int
	Errors  int
}

// ScanModelLayerCounts runs the same source selection BuildModels uses
// (gate.ScanAuthoredModels: ordinary domain -> spec/ on disk; self-hosting
// domain -> the focused implemented_by/verified_by-named engine file slice)
// and reduces it to counts only. Returns the zero value, not an error, when
// spec/ does not exist yet or no authored links name engine files yet --
// mirroring BuildModels's own "nothing to show" branches (a calm, expected
// state, not a scan failure).
func ScanModelLayerCounts(g *ontology.Graph) (ModelLayerCounts, error) {
	files, err := gate.ScanAuthoredModels(g)
	if err != nil {
		return ModelLayerCounts{}, err
	}

	var c ModelLayerCounts
	c.Files = len(files)
	for _, f := range files {
		c.Errors += len(f.Errors)
		for _, obj := range f.Objects {
			c.Objects++
			c.Fields += len(obj.Fields)
			c.Methods += len(obj.Methods)
		}
	}
	return c, nil
}

// modelKindHeadingSuffix renders an object's "(kind)" or "(kind, modelkind)"
// heading parenthetical (task #394, W1.2): obj.ModelKind == "object" (the
// common-case default) or "" (empty/unset -- defense only, should never
// happen post-classification since classifyModelKind always assigns one of
// the five values) renders exactly as before this task, "kind" alone --
// preserving byte-identical rendering for every object whose classification
// stays the ordinary default, so #393's existing byte-identity fixture test
// needs no update unless it genuinely contains a spec/policy/-rooted or
// value-shaped object. Any OTHER ModelKind ("port"/"mock"/"value"/"policy")
// appends itself after a comma, e.g. "interface, port" or "struct, mock", so
// the semantic classification is visible without disturbing the common case.
func modelKindHeadingSuffix(obj modelObject) string {
	if obj.ModelKind == "" || obj.ModelKind == "object" {
		return obj.Kind
	}
	return obj.Kind + ", " + obj.ModelKind
}

// itoa is a tiny local wrapper so this file does not need to import
// strconv solely for one-off int-to-string conversions in the summary line.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// modelDoc picks, from a doc comment authored with `>>>>> lang=<code>` blocks,
// the block of the view's language (falling back to the default language, then
// to the first block). A `>>>>> lang=*` block is a verbatim value for every
// language. A doc with no markers is returned as written. Without this, every
// language view of MODELS printed all the blocks flattened into one cell.
func modelDoc(g *ontology.Graph, doc string) string {
	if !strings.Contains(doc, ">>>>> lang=") {
		return doc
	}
	type block struct {
		language string
		lines    []string
	}
	var blocks []*block
	var current *block
	for _, line := range strings.Split(doc, "\n") {
		if trimmed := strings.TrimSpace(line); strings.HasPrefix(trimmed, ">>>>> lang=") {
			current = &block{language: strings.TrimSpace(strings.TrimPrefix(trimmed, ">>>>> lang="))}
			blocks = append(blocks, current)
			continue
		}
		if current != nil {
			current.lines = append(current.lines, line)
		}
	}
	if len(blocks) == 0 {
		return doc
	}
	text := func(b *block) string { return strings.TrimSpace(strings.Join(b.lines, "\n")) }
	want := renderLanguage(g)
	fallback := ""
	if g != nil {
		fallback = g.DefaultLanguage
	}
	for _, candidate := range []string{want, "*", fallback} {
		if candidate == "" {
			continue
		}
		for _, b := range blocks {
			if b.language == candidate {
				return text(b)
			}
		}
	}
	return text(blocks[0])
}
