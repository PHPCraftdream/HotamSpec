package gate

import (
	"html"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/docbundle"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// spec_topics.go renders the pages of a domain that lists topics: one page per
// topic, rules with their examples first, then every other requirement with its
// reason and proof. A page is read on its own; SPEC.md is the way in.

type topicPage struct {
	topic        ontology.Topic
	path         string // under the domain directory
	rules, other []ontology.Requirement
}

// topicPages sorts the requirements into the listed topics; a topic nobody
// uses has no page. A requirement of an unlisted topic is reported by
// check_requirement_topic_listed.
func topicPages(g *ontology.Graph, layout docbundle.Layout, language string) ([]topicPage, error) {
	byTopic := map[string][]ontology.Requirement{}
	for _, r := range g.Requirements {
		if r.Status != ontology.StatusREJECTED {
			id := ontology.TopicOf(r)
			byTopic[id] = append(byTopic[id], r)
		}
	}
	var pages []topicPage
	for _, topic := range g.Topics {
		reqs := byTopic[topic.ID]
		if len(reqs) == 0 {
			continue
		}
		sort.Slice(reqs, func(i, j int) bool {
			if reqs[i].DeclOrder != reqs[j].DeclOrder {
				return reqs[i].DeclOrder < reqs[j].DeclOrder
			}
			return reqs[i].ID < reqs[j].ID
		})
		pagePath, err := layout.SpecShardPath(language, "topic/"+topic.ID+".md")
		if err != nil {
			return nil, err
		}
		page := topicPage{topic: topic, path: pagePath}
		for _, r := range reqs {
			if r.AtomDiscovered {
				page.rules = append(page.rules, r)
			} else {
				page.other = append(page.other, r)
			}
		}
		pages = append(pages, page)
	}
	return pages, nil
}

// topicWriter collects lines in one language and keeps the first error.
type topicWriter struct {
	g        *ontology.Graph
	language string
	page     string
	pageOf   map[string]string // requirement id -> page path
	lines    []string
	err      error
}

func (w *topicWriter) text(template string, args ...any) string {
	text, err := specText(w.language, template, args...)
	if err != nil && w.err == nil {
		w.err = err
	}
	return text
}

func (w *topicWriter) add(lines ...string) { w.lines = append(w.lines, lines...) }

// link points from the page to another file of the domain or the code.
func (w *topicWriter) link(label, target string) string {
	from, err1 := filepath.Abs(filepath.Join(w.g.DomainDir, filepath.FromSlash(path.Dir(w.page))))
	to, err2 := filepath.Abs(target)
	if err1 != nil || err2 != nil {
		return label
	}
	relative, err := filepath.Rel(from, to)
	if err != nil {
		return label
	}
	return "[" + label + "](" + filepath.ToSlash(relative) + ")"
}

func (w *topicWriter) codeLinks(references []string) string {
	root := SpecRootForGraph(w.g)
	links := make([]string, 0, len(references))
	for _, reference := range references {
		file, symbol, ok := ParseFileColonSymbol(strings.TrimSpace(reference))
		if !ok {
			continue
		}
		links = append(links, w.link("`"+symbol+"`", filepath.Join(root, filepath.FromSlash(file))))
	}
	return strings.Join(links, ", ")
}

func (w *topicWriter) requirementLink(id string) string {
	page, ok := w.pageOf[id]
	if !ok {
		return "`" + id + "`"
	}
	target := "#rule-" + id
	if page != w.page {
		target = path.Base(page) + target
	}
	return "[`" + id + "`](" + target + ")"
}

// footer is what every requirement carries besides its text: why, where it
// lives, what proves it and what it builds on.
func (w *topicWriter) footer(r ontology.Requirement) {
	if why := strings.TrimSpace(r.Why); why != "" {
		w.add(w.text("**Why:** %s", specCell(why)), "")
	}
	var parts []string
	if code := w.codeLinks(r.ImplementedBy); code != "" {
		parts = append(parts, w.text("**Code:** %s", code))
	}
	if proof := w.proof(r); proof != "" {
		parts = append(parts, proof)
	}
	if base := w.bases(r); base != "" {
		parts = append(parts, w.text("**Builds on:** %s", base))
	}
	if len(parts) > 0 {
		w.add(strings.Join(parts, " · "), "")
	}
}

func (w *topicWriter) proof(r ontology.Requirement) string {
	var by []string
	if tests := w.codeLinks(r.VerifiedBy); tests != "" {
		by = append(by, tests)
	}
	for _, name := range r.EnforcedBy {
		by = append(by, "`"+name+"`")
	}
	switch {
	case r.Enforcement == ontology.EnforcementENFORCED && len(by) > 0:
		return w.text("**Proven by:** %s", strings.Join(by, ", "))
	case r.Enforceability == ontology.EnforceabilityINHERENTLY_PROSE:
		return w.text("**Judged by a person**")
	case strings.TrimSpace(r.BlockedOn) != "":
		return w.text("**Not proven yet, waits for:** %s", specCell(r.BlockedOn))
	}
	return w.text("**Not proven yet**")
}

func (w *topicWriter) bases(r ontology.Requirement) string {
	var ids []string
	for _, relation := range r.Relations {
		if relation.Kind == "refines" || relation.Kind == "depends_on" {
			ids = append(ids, w.requirementLink(relation.Target))
		}
	}
	return strings.Join(ids, ", ")
}

func (w *topicWriter) header(title string) {
	w.add(w.text(specBanner))
	reader, err := specReaderHeaderLine(w.g, w.language)
	if err != nil && w.err == nil {
		w.err = err
	}
	if reader != "" {
		w.add(reader)
	}
	w.add("", title, "")
}

func (w *topicWriter) rules(reqs []ontology.Requirement, rows map[string]SpecRow, models []ModelFile) error {
	seen := map[string]string{}
	for _, group := range analystGroups(reqs, models) {
		heading, err := renderAnalystObject(w.g, group, w.language)
		if err != nil {
			return err
		}
		w.add(heading...)
		for _, r := range group.reqs {
			if rows[r.ID].sourceError != nil {
				return rows[r.ID].sourceError
			}
			rendered, err := renderNormativeRequirementAt(w.g, rows[r.ID], w.language, seen, "###", models, true, w.page)
			if err != nil {
				return err
			}
			w.add(rendered...)
			w.add("`"+r.ID+"`", "")
			w.footer(r)
		}
	}
	return nil
}

func (w *topicWriter) others(reqs []ontology.Requirement, rows map[string]SpecRow) error {
	if len(reqs) == 0 {
		return nil
	}
	w.add(w.text("## Requirements"), "")
	for _, r := range reqs {
		claim, err := specClaim(w.g, r, w.language)
		if err != nil {
			return err
		}
		w.add("<a id=\""+html.EscapeString("rule-"+r.ID)+"\"></a>", "", "### `"+r.ID+"`", "", specCell(claim), "")
		if r.Status != ontology.StatusSETTLED {
			w.add(w.text("_Not accepted yet: %s._", specCell(r.Status)), "")
		}
		for _, outcome := range rows[r.ID].outcomes {
			for _, artifact := range outcome.artifacts {
				steps, err := renderSpecArtifact(artifact, claim, w.language)
				if err != nil {
					return err
				}
				w.add(steps...)
			}
			for _, artifact := range outcome.failedArtifacts {
				steps, err := renderFailedSpecArtifact(artifact, w.language)
				if err != nil {
					return err
				}
				w.add(steps...)
			}
		}
		w.footer(r)
	}
	return nil
}

// renderTopicPages returns the pages by path and the topic part of the index.
func renderTopicPages(g *ontology.Graph, rows map[string]SpecRow, layout docbundle.Layout, language, indexPath string) (map[string]string, []string, error) {
	pages, err := topicPages(g, layout, language)
	if err != nil {
		return nil, nil, err
	}
	models, err := ScanAuthoredModels(g)
	if err != nil {
		return nil, nil, err
	}
	pageOf := map[string]string{}
	for _, page := range pages {
		for _, r := range append(append([]ontology.Requirement(nil), page.rules...), page.other...) {
			pageOf[r.ID] = page.path
		}
	}
	docs := map[string]string{}
	index := topicWriter{g: g, language: language, page: indexPath}
	index.add(index.text("Start here: open the topic you need. Each page can be read on its own."), "",
		index.text("| Topic | Rules with examples | Other requirements |"), "|---|---:|---:|")
	for _, page := range pages {
		title := page.topic.TitleIn(language)
		w := topicWriter{g: g, language: language, page: page.path, pageOf: pageOf}
		w.header("# " + title)
		w.add(w.link(w.text("Contents"), filepath.Join(g.DomainDir, filepath.FromSlash(indexPath))), "")
		if err := w.rules(page.rules, rows, models); err != nil {
			return nil, nil, err
		}
		if err := w.others(page.other, rows); err != nil {
			return nil, nil, err
		}
		if w.err != nil {
			return nil, nil, w.err
		}
		docs[page.path] = strings.TrimRight(strings.Join(w.lines, "\n"), " \t\r\n") + "\n"
		index.add("| " + index.link(specCell(title), filepath.Join(g.DomainDir, filepath.FromSlash(page.path))) +
			" | " + strconv.Itoa(len(page.rules)) + " | " + strconv.Itoa(len(page.other)) + " |")
	}
	return docs, index.lines, index.err
}
