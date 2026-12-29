package rules

import (
	"regexp"
	"slices"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// >>>>> lang=en
// RequirementStage is the status text of a requirement.
//
// >>>>> lang=ru
// RequirementStage — текст статуса требования.
type RequirementStage struct {
	Status string
}

// >>>>> lang=en
// A requirement is a draft, settled, open or rejected
// not: A requirement in any other status is refused
//
// >>>>> lang=ru
// Требование — черновик, утверждено, открыто или отклонено
// not: Требование в любом другом статусе отвергается
func (s RequirementStage) IsKnown() bool {
	_, known := ontology.RequirementStatusLifecycle.Matches(s.Status)
	return known
}

// >>>>> lang=en
// Question is what an open requirement waits for.
//
// >>>>> lang=ru
// Question — чего ждёт открытое требование.
type Question struct {
	Status string
}

// >>>>> lang=en
// An open requirement states the question it waits for
// not: An open requirement without a question gives nobody anything to decide
//
// >>>>> lang=ru
// Открытое требование называет вопрос, ответа на который оно ждёт
// not: Открытое требование без вопроса никому не даёт, что решать
func (q Question) IsStated() bool {
	return !strings.HasPrefix(q.Status, ontology.StatusOPENPrefix) || q.text() != ""
}

func (q Question) text() string { return inParentheses(q.Status, ontology.StatusOPENPrefix) }

// >>>>> lang=en
// Enforcement is how firmly a requirement says it is held.
//
// >>>>> lang=ru
// Enforcement — насколько твёрдо, по его словам, держится требование.
type Enforcement struct {
	Level string
}

// >>>>> lang=en
// A requirement says how it is held: by a check, by the structure, or only as prose
// not: A requirement with any other level of enforcement is refused
//
// >>>>> lang=ru
// Требование говорит, чем оно держится: проверкой, структурой или только текстом
// not: Требование с любым другим уровнем обеспечения отвергается
func (e Enforcement) IsKnown() bool {
	_, known := ontology.EnforcementLevels[e.Level]
	return known
}

// >>>>> lang=en
// Enforceability is whether a check could ever hold a requirement.
//
// >>>>> lang=ru
// Enforceability — может ли проверка вообще удержать требование.
type Enforceability struct {
	Kind string
}

// >>>>> lang=en
// A requirement says whether a check could prove it or only a person can judge it
// not: A requirement with any other kind of enforceability is refused
//
// >>>>> lang=ru
// Требование говорит, может ли его доказать проверка или судить о нём может только человек
// not: Требование с любым другим видом проверяемости отвергается
func (e Enforceability) IsKnown() bool {
	_, known := ontology.EnforceabilityKinds[e.Kind]
	return known
}

// >>>>> lang=en
// Proof is what an enforced requirement rests on. Checks leaves out the checks
// that can never fail.
//
// >>>>> lang=ru
// Proof — на чём держится обеспеченное требование. В Checks не входят проверки, которые не могут не пройти.
type Proof struct {
	Enforcement string
	Checks      []string
	Code        []string
	Tests       []string
}

// >>>>> lang=en
// An enforced requirement names a working check, or both the code that embodies it and the test that proves it
// not: An enforced requirement with neither a working check nor both code and test is refused
//
// >>>>> lang=ru
// Обеспеченное требование называет действующую проверку либо и код, который его воплощает, и тест, который его доказывает
// not: Обеспеченное требование без действующей проверки и без пары «код и тест» отвергается
func (p Proof) IsReal() bool {
	return p.Enforcement != ontology.EnforcementENFORCED || namesAny(p.Checks) || p.isAuthored()
}

func (p Proof) isAuthored() bool { return namesAny(p.Code) && namesAny(p.Tests) }

// >>>>> lang=en
// DecisionTag is the number of an open decision on a requirement; TakenBy are
// the other requirements that carry the same tag.
//
// >>>>> lang=ru
// DecisionTag — номер открытого решения у требования; TakenBy — другие требования с той же меткой.
type DecisionTag struct {
	Tag     string
	Status  string
	TakenBy []string
}

// >>>>> lang=en
// A decision tag reads M followed by a positive number without leading zeros
// not: A tag in another form, such as M0 or M012, is refused
//
// >>>>> lang=ru
// Метка решения — это M и за ней положительное число без нулей впереди
// not: Метка другого вида, например M0 или M012, отвергается
func (d DecisionTag) HasForm() bool { return decisionTag.MatchString(d.Tag) }

// >>>>> lang=en
// A decision tag belongs to one requirement only
// not: A tag already carried by another requirement is refused
//
// >>>>> lang=ru
// Метка решения принадлежит только одному требованию
// not: Метка, которая уже стоит у другого требования, отвергается
func (d DecisionTag) IsFree() bool { return len(d.TakenBy) == 0 }

// >>>>> lang=en
// A decision tag stands only on an open requirement
// not: A tag on a requirement that is not open is refused
//
// >>>>> lang=ru
// Метка решения стоит только на открытом требовании
// not: Метка на требовании, которое не открыто, отвергается
func (d DecisionTag) IsOnOpen() bool { return strings.HasPrefix(d.Status, ontology.StatusOPENPrefix) }

var decisionTag = regexp.MustCompile(`^M[1-9][0-9]*$`)

// >>>>> lang=en
// Attestation is the evidence of one review.
//
// >>>>> lang=ru
// Attestation — свидетельства одного просмотра.
type Attestation struct {
	Evidence []string
}

// >>>>> lang=en
// A review mark carries at least one piece of evidence that is not blank
// not: A review mark without evidence is only a moved date
//
// >>>>> lang=ru
// Отметка о просмотре несёт хотя бы одно непустое свидетельство
// not: Отметка о просмотре без свидетельства — это лишь передвинутая дата
func (a Attestation) IsGiven() bool {
	return namesAny(a.Evidence)
}

func namesAny(list []string) bool {
	return slices.ContainsFunc(list, func(entry string) bool { return !isBlank(entry) })
}
