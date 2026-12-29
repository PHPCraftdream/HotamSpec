package invariants

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	hotamspec "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

// TestCheckLanguageBundleComplete_SecondLanguage enforces R-language-bundle-complete.
func TestCheckLanguageBundleComplete_SecondLanguage(t *testing.T) {
	t.Parallel()
	s := hotamspec.NewScenario(t, "R-language-bundle-complete",
		"A domain that declares a second language is refused until every rule has a phrase in it")
	s.In("ru", "Домен, который объявил второй язык, получает отказ, пока у каждого правила нет фразы на нём")
	const english = `package model

type Order struct{}

// >>>>> lang=en
// Order total
func (Order) Total() int { return 5 }
`
	const both = `package model

type Order struct{}

// >>>>> lang=en
// Order total
// >>>>> lang=ru
// Сумма заказа
func (Order) Total() int { return 5 }
`
	domainDir := writeAuthoredSpecFixture(t, "spec/model/order.go", english)
	writeFile := func(rel, body string) {
		path := filepath.Join(domainDir, filepath.FromSlash(rel))
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	writeFile("spec/go.mod", "module shop-spec\n\ngo 1.25\n")
	graph := func() *ontology.Graph {
		return &ontology.Graph{DomainDir: domainDir, Languages: []string{"en", "ru"}, DefaultLanguage: "en"}
	}
	s.Given("a domain that declares two languages, English and Russian")
	s.In("ru", "домен, который объявляет два языка, английский и русский")
	s.Given("one rule in its code described only in English")
	s.In("ru", "одно правило в его коде описано только по-английски")

	refused := runCheck(t, "check_language_bundle_complete", graph())
	s.When("the domain is checked")
	s.In("ru", "домен проверяют")
	s.Then("the check refuses", len(refused) > 0)
	s.In("ru", "проверка отказывает")
	s.Then("the refusal says the Russian phrase is missing",
		len(refused) == 1 && strings.Contains(refused[0].Message, `language "ru": missing language block`))
	s.In("ru", "в отказе сказано, что нет русской фразы")

	writeFile("spec/model/order.go", both)
	s.When("the Russian phrase is added and the domain is checked again")
	s.In("ru", "русскую фразу добавляют и проверяют домен снова")
	s.Then("nothing is reported", len(runCheck(t, "check_language_bundle_complete", graph())) == 0)
	s.In("ru", "ни о чём не сообщается")
}
