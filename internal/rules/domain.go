package rules

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

// >>>>> lang=en
// Jurisdiction is a check of a graph and what the graph's domain declares.
//
// >>>>> lang=ru
// Jurisdiction — проверка графа и то, что объявляет домен этого графа.
type Jurisdiction struct {
	FrameworkOnly bool
	SelfHosting   bool
}

// >>>>> lang=en
// A check of the framework's own machinery runs only on a graph whose domain declares it models the framework itself
// not: A check of the framework's own machinery stays silent on any other domain
//
// >>>>> lang=ru
// Проверка внутренних механизмов фреймворка работает только на графе, домен которого объявил, что моделирует сам фреймворк
// not: В любом другом домене проверка внутренних механизмов фреймворка молчит
func (j Jurisdiction) IsInForce() bool { return !j.FrameworkOnly || j.SelfHosting }

// >>>>> lang=en
// ClaimAuthority is what a domain declares about where requirement texts come from.
//
// >>>>> lang=ru
// ClaimAuthority — что домен объявляет о том, откуда берутся тексты требований.
type ClaimAuthority struct {
	Atoms          bool
	FullDiscipline bool
	ScenarioClaims bool
}

// >>>>> lang=en
// The text of a requirement is held to what its proof produces in a domain of self-executing atoms, or in a full-discipline domain that takes claims from scenarios
// not: Full discipline alone, or scenario claims without it, leave the text as written
//
// >>>>> lang=ru
// Текст требования обязан совпадать с тем, что даёт его доказательство, в домене самоисполняющихся атомов или в домене полной дисциплины, который берёт формулировки из сценариев
// not: Одна полная дисциплина или одни формулировки из сценариев без неё оставляют текст таким, как написан
func (a ClaimAuthority) IsBinding() bool { return a.Atoms || (a.FullDiscipline && a.ScenarioClaims) }

// >>>>> lang=en
// Body is the size of the code of an atom or of its helper.
//
// >>>>> lang=ru
// Body — размер кода атома или его помощника.
type Body struct {
	Statements int
	Depth      int
}

// >>>>> lang=en
// The strict shape holds a body to five statements, nested ones counted
// not: A sixth statement breaks the strict shape
//
// >>>>> lang=ru
// Строгая форма ограничивает тело пятью операторами, считая вложенные
// not: Шестой оператор нарушает строгую форму
func (b Body) FitsStatements() bool { return b.Statements <= BodyMaxStatements }

// >>>>> lang=en
// The strict shape allows one level of branching
// not: A branch inside a branch breaks the strict shape
//
// >>>>> lang=ru
// Строгая форма допускает один уровень ветвления
// not: Ветвление внутри ветвления нарушает строгую форму
func (b Body) FitsDepth() bool { return b.Depth <= BodyMaxBranchDepth }

// The limits of the strict shape.
const (
	BodyMaxStatements  = 5
	BodyMaxBranchDepth = 1
)

// >>>>> lang=en
// Citation is what the implemented_by of a requirement cites: code that can run and bare types.
//
// >>>>> lang=ru
// Citation — что называет implemented_by требования: код, который можно выполнить, и голые типы.
type Citation struct {
	Status         string
	FullDiscipline bool
	Runnable       int
	Types          int
}

// >>>>> lang=en
// A settled requirement of a full-discipline domain does not cite bare types alone as its implementation
// not: A settled requirement that cites types and no function or method is refused
//
// >>>>> lang=ru
// Утверждённое требование домена с полной дисциплиной не называет своей реализацией одни голые типы
// not: Утверждённое требование, которое называет типы и ни одной функции или метода, отвергается
func (c Citation) HasRunnableCode() bool { return c.Runnable > 0 || c.Types == 0 || !c.isPromised() }

func (c Citation) isPromised() bool { return c.FullDiscipline && c.Status == ontology.StatusSETTLED }
