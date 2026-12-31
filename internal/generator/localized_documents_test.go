package generator

import (
	"errors"
	"maps"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/docbundle"
	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/localization"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestLocalizedBundleSelectsMatchingViewPathsAndPreservesAuthoredData(t *testing.T) {
	t.Parallel()
	g := loadFixtureGraph(t)
	g.Languages = []string{"ru", "en"}
	g.DefaultLanguage = "ru"
	g.RenderLanguage = "caller-view"
	g.SelfExecutingAtoms = true
	g.Requirements[0].ImplementedBy = []string{"spec/model/person.go:Person"}
	claimRU := "Preserve exact SDK output: A/B; code `R-X`"
	claimEN := "Preserve exact SDK output: English; code `R-X`"
	for i := range g.Requirements {
		if g.Requirements[i].ClaimTexts == nil {
			g.Requirements[i].ClaimTexts = make(ontology.LocalizedText)
		}
		g.Requirements[i].ClaimTexts["ru"] = g.Requirements[i].Claim
		g.Requirements[i].ClaimTexts["en"] = g.Requirements[i].Claim
	}
	g.Requirements[0].Claim = claimRU
	g.Requirements[0].ClaimTexts["ru"] = claimRU
	g.Requirements[0].ClaimTexts["en"] = claimEN

	layout, err := docbundle.NewLayout(g.Languages, g.DefaultLanguage)
	if err != nil {
		t.Fatalf("NewLayout: %v", err)
	}
	specDocs := make(map[string]string)
	for _, language := range g.Languages {
		indexPath, err := layout.SpecIndexPath(language)
		if err != nil {
			t.Fatalf("SpecIndexPath(%s): %v", language, err)
		}
		shardPath, err := layout.SpecShardPath(language, gate.SpecPackage(g.Requirements[0])+".md")
		if err != nil {
			t.Fatalf("SpecShardPath(%s): %v", language, err)
		}
		for path, content := range map[string]string{
			indexPath: "# SPEC index " + language + "\n",
			shardPath: "# Person " + language + "\n",
		} {
			relative, err := filepath.Rel(filepath.FromSlash("docs/gen"), filepath.FromSlash(path))
			if err != nil {
				t.Fatalf("SPEC path %q is outside docs/gen: %v", path, err)
			}
			specDocs[filepath.ToSlash(relative)] = content
		}
	}
	docs, err := BuildLocalizedDocumentsWithSnapshot(g, "fixture-domain", t.TempDir(), "2026-10-04", nil, specDocs)
	if err != nil {
		t.Fatalf("BuildLocalizedDocumentsWithSnapshot: %v", err)
	}

	requirementsRU, ok := docs["docs/gen/REQUIREMENTS.md"]
	if !ok {
		t.Fatal("localized bundle omitted Russian REQUIREMENTS projection")
	}
	requirementsEN, ok := docs["docs/gen/REQUIREMENTS.en.md"]
	if !ok {
		t.Fatal("localized bundle omitted English REQUIREMENTS projection")
	}
	for language, content := range map[string]string{"ru": requirementsRU, "en": requirementsEN} {
		want := claimRU
		other := claimEN
		if language == "en" {
			want, other = claimEN, claimRU
		}
		if !strings.Contains(content, want) {
			t.Errorf("%s view omitted its authored claim text: %q", language, want)
		}
		if strings.Contains(content, other) {
			t.Errorf("%s view included another language's authored claim text: %q", language, other)
		}
	}

	repoMapRU, ok := docs["docs/gen/REPO-MAP.md"]
	if !ok {
		t.Fatal("localized bundle omitted Russian repository map")
	}
	repoMapEN, ok := docs["docs/gen/REPO-MAP.en.md"]
	if !ok {
		t.Fatal("localized bundle omitted English repository map")
	}
	for language, content := range map[string]string{"ru": repoMapRU, "en": repoMapEN} {
		indexPath, err := layout.SpecIndexPath(language)
		if err != nil {
			t.Fatalf("SpecIndexPath(%s): %v", language, err)
		}
		shardPath, err := layout.SpecShardPath(language, gate.SpecPackage(g.Requirements[0])+".md")
		if err != nil {
			t.Fatalf("SpecShardPath(%s): %v", language, err)
		}
		for _, want := range []string{"domains/fixture-domain/" + filepath.ToSlash(indexPath), "domains/fixture-domain/" + filepath.ToSlash(shardPath)} {
			if !strings.Contains(content, want) {
				t.Errorf("%s repository map does not point to its own SPEC view %q", language, want)
			}
		}
	}
	indexEN, _ := layout.SpecIndexPath("en")
	indexRU, _ := layout.SpecIndexPath("ru")
	if strings.Contains(repoMapRU, "domains/fixture-domain/"+filepath.ToSlash(indexEN)) || strings.Contains(repoMapEN, "domains/fixture-domain/"+filepath.ToSlash(indexRU)) {
		t.Fatal("a repository map linked into a different language's SPEC family")
	}
	if g.RenderLanguage != "caller-view" {
		t.Fatalf("localized rendering mutated the shared graph locale: %q", g.RenderLanguage)
	}
}

func TestLocalizedBundleRefusesUnsupportedLanguageBeforeReturningDocs(t *testing.T) {
	t.Parallel()
	g := loadFixtureGraph(t)
	g.Languages = []string{"fr"}
	g.DefaultLanguage = "fr"
	_, err := BuildLocalizedDocumentsWithSnapshot(g, "fixture-domain", t.TempDir(), "2026-10-04", nil, nil)
	var missing *localization.MissingTranslation
	if !errors.As(err, &missing) || missing.Language != "fr" {
		t.Fatalf("localized bundle error = %#v, want typed missing-catalog refusal", err)
	}
}

func TestLocalizedSingleLanguageWithoutDefaultKeepsPlainClaims(t *testing.T) {
	t.Parallel()
	g := loadFixtureGraph(t)
	g.Languages = []string{"ru"}
	g.DefaultLanguage = ""
	for i := range g.Requirements {
		g.Requirements[i].ClaimTexts = nil
	}
	claim := "простая одноязычная норма без таблицы переводов"
	g.Requirements[0].Claim = claim
	docs, err := BuildLocalizedDocumentsWithSnapshot(g, "fixture-domain", t.TempDir(), "2026-10-04", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(docs["docs/gen/REQUIREMENTS.md"], claim) {
		t.Fatal("single-language bundle lost its primary plain claim")
	}
	if _, exists := docs["docs/gen/REQUIREMENTS.ru.md"]; exists {
		t.Fatal("single-language bundle unexpectedly switched to suffixed layout")
	}
}

func TestLocalizedBundleRefusesEmptySecondaryClaim(t *testing.T) {
	t.Parallel()
	g := loadFixtureGraph(t)
	g.Languages = []string{"en", "ru"}
	g.DefaultLanguage = "en"
	for i := range g.Requirements {
		g.Requirements[i].ClaimTexts = ontology.LocalizedText{"en": g.Requirements[i].Claim, "ru": " "}
	}
	docs, err := BuildLocalizedDocumentsWithSnapshot(g, "fixture-domain", t.TempDir(), "2026-10-04", nil, nil)
	var missing *localization.MissingTranslation
	if !errors.As(err, &missing) || missing.Language != "ru" || docs != nil {
		t.Fatalf("empty secondary claim did not refuse the entire bundle: docs=%v err=%v", docs, err)
	}
}

// framework/ is shared by every domain of a project: whichever domain writes a
// language, the path and the bytes are the same, and only English is unsuffixed.
func TestSharedFrameworkPagesDoNotDependOnTheWritingDomain(t *testing.T) {
	t.Parallel()
	pages := func(languages ...string) map[string]string {
		g := loadFixtureGraph(t)
		g.Languages, g.DefaultLanguage = languages, languages[0]
		for i := range g.Requirements {
			g.Requirements[i].ClaimTexts = ontology.LocalizedText{}
			for _, language := range languages {
				g.Requirements[i].ClaimTexts[language] = g.Requirements[i].Claim
			}
		}
		docs, err := BuildLocalizedDocumentsWithSnapshot(g, "fixture-domain", t.TempDir(), "2026-10-04", nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		shared := map[string]string{}
		for path, content := range docs {
			if strings.HasPrefix(path, "framework/") {
				shared[path] = content
			}
		}
		return shared
	}
	russian, both, english := pages("ru"), pages("en", "ru"), pages("en")
	if len(russian) == 0 || len(english) == 0 {
		t.Fatal("a full-profile domain must write framework/ pages")
	}
	for path, content := range russian {
		if !strings.HasSuffix(path, ".ru.md") {
			t.Errorf("a Russian domain writes the unsuffixed %s", path)
		}
		if both[path] != content {
			t.Errorf("%s differs between a Russian and a bilingual domain", path)
		}
	}
	for path := range english {
		if _, clash := russian[path]; clash {
			t.Errorf("English and Russian domains both write %s", path)
		}
	}
}

// Every link of the command index leads to a page of the same bundle and language.
func TestToolIndexLinksToThePagesOfItsLanguage(t *testing.T) {
	t.Parallel()
	link := regexp.MustCompile(`\]\(([^)#]+\.md)\)`)
	for _, languages := range [][]string{{"en"}, {"ru"}, {"zh"}, {"ru", "en"}, {"en", "ru"}} {
		g := loadFixtureGraph(t)
		g.Languages, g.DefaultLanguage = languages, languages[0]
		for i := range g.Requirements {
			g.Requirements[i].ClaimTexts = ontology.LocalizedText{}
			for _, language := range languages {
				g.Requirements[i].ClaimTexts[language] = g.Requirements[i].Claim
			}
		}
		docs, err := BuildLocalizedDocumentsWithSnapshot(g, "fixture-domain", t.TempDir(), "2026-10-04", nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		indexes := 0
		for path, text := range docs {
			suffix, isIndex := strings.CutPrefix(path, "framework/tools/INDEX")
			if !isIndex {
				continue
			}
			indexes++
			links := link.FindAllStringSubmatch(text, -1)
			if len(links) == 0 {
				t.Errorf("%v: %s links nowhere", languages, path)
			}
			for _, found := range links {
				if _, exists := docs["framework/tools/"+found[1]]; !exists || !strings.HasSuffix(found[1], suffix) {
					t.Errorf("%v: %s links to %s", languages, path, found[1])
					break
				}
			}
		}
		if indexes != len(languages) {
			t.Errorf("%v: %d indexes", languages, indexes)
		}
	}
}

// The map lists every SPEC page of its language that was published, and no other.
func TestLocalizedRepoMapListsEverySpecPage(t *testing.T) {
	t.Parallel()
	g := loadFixtureGraph(t)
	g.Languages, g.DefaultLanguage = []string{"en", "ru"}, "en"
	for i := range g.Requirements {
		g.Requirements[i].ClaimTexts = ontology.LocalizedText{"en": g.Requirements[i].Claim, "ru": g.Requirements[i].Claim}
	}
	pages := map[string]map[string]string{
		"docs/gen/REPO-MAP.md":    {"SPEC.md": "# a\n", "spec/model.md": "# b\n", "spec/topic/orders.md": "# c\n"},
		"docs/gen/REPO-MAP.ru.md": {"SPEC.ru.md": "# a\n", "spec/ru/model.md": "# b\n", "spec/ru/topic/orders.md": "# c\n"},
	}
	specDocs := map[string]string{}
	for _, own := range pages {
		maps.Copy(specDocs, own)
	}
	docs, err := BuildLocalizedDocumentsWithSnapshot(g, "fixture-domain", t.TempDir(), "2026-10-04", nil, specDocs)
	if err != nil {
		t.Fatal(err)
	}
	for path, own := range pages {
		for page := range specDocs {
			_, want := own[page]
			if got := strings.Contains(docs[path], "docs/gen/"+page+"`"); got != want {
				t.Errorf("%s lists %s: %v, want %v", path, page, got, want)
			}
		}
	}
}
