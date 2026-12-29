package rules

import (
	"slices"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// >>>>> lang=en
// Reading is one recorded verdict on whether a phrase says what its code does.
//
// >>>>> lang=ru
// Reading — один записанный вердикт о том, говорит ли фраза то, что делает её код.
type Reading struct {
	ReviewerKind string
	Reviewer     string
	Verdict      string
	Rationale    string
}

// >>>>> lang=en
// A reading is made by a person or a language model, never by the engine
// not: A reading by the engine, or by an unnamed kind of reader, is refused
//
// >>>>> lang=ru
// Прочтение делает человек или языковая модель и никогда — движок
// not: Прочтение от движка или от неназванного вида читателя отвергается
func (r Reading) HasReaderKind() bool { return slices.Contains(ReviewerKinds, r.ReviewerKind) }

// >>>>> lang=en
// A reading names who read
// not: A reading with a blank reader is refused
//
// >>>>> lang=ru
// Прочтение называет, кто читал
// not: Прочтение, у которого читатель не указан, отвергается
func (r Reading) HasReader() bool { return !isBlank(r.Reviewer) }

// >>>>> lang=en
// A reading gives one of the four verdicts: matches, partial, mismatch or cannot judge
// not: A verdict outside this list is refused
//
// >>>>> lang=ru
// Прочтение даёт один из четырёх вердиктов: совпадает, совпадает частично, не совпадает или судить нельзя
// not: Вердикт не из этого списка отвергается
func (r Reading) HasVerdict() bool { return slices.Contains(Verdicts, r.Verdict) }

// >>>>> lang=en
// A reading says why its verdict follows
// not: A reading with a blank reason is refused
//
// >>>>> lang=ru
// Прочтение говорит, почему вердикт такой
// not: Прочтение с пустой причиной отвергается
func (r Reading) HasReason() bool { return !isBlank(r.Rationale) }

// Verdicts a reader may record. "cannot_judge" is a legitimate answer.
var Verdicts = []string{"matches", "partial", "mismatch", "cannot_judge"}

// ReviewerKinds a reading may name. There is deliberately no "engine".
var ReviewerKinds = []string{"human", "llm"}

// >>>>> lang=en
// Qualification is what an author says about a requirement that is not simply verified.
//
// >>>>> lang=ru
// Qualification — что автор говорит о требовании, которое не просто проверено.
type Qualification struct {
	Status    string
	Rationale string
	Profile   string
	Sources   int
}

// >>>>> lang=en
// An author may call a requirement only unsupported, unreachable or unverified
// not: A verdict that only a run can give, such as verified, is refused
//
// >>>>> lang=ru
// Автор может назвать требование только неподдерживаемым, недостижимым или непроверенным
// not: Вердикт, который даёт только запуск, например «проверено», отвергается
func (q Qualification) IsAuthored() bool {
	return slices.Contains([]string{ontology.CoverageUnsupported, ontology.CoverageUnreachable, ontology.CoverageUnverified}, q.Status)
}

// >>>>> lang=en
// A coverage qualification gives its reason
// not: A qualification with a blank reason is refused
//
// >>>>> lang=ru
// Оговорка о покрытии называет свою причину
// not: Оговорка с пустой причиной отвергается
func (q Qualification) HasRationale() bool { return !isBlank(q.Rationale) }

// >>>>> lang=en
// A requirement called unreachable names the profile where it cannot be reached
// not: An unreachable qualification with a blank profile is refused
//
// >>>>> lang=ru
// Требование, названное недостижимым, называет профиль, в котором до него не дойти
// not: Оговорка о недостижимости с пустым профилем отвергается
func (q Qualification) NamesProfile() bool {
	return q.Status != ontology.CoverageUnreachable || !isBlank(q.Profile)
}

// >>>>> lang=en
// A requirement called unsupported or unreachable names at least one source
// not: Such a qualification without a source link is refused
//
// >>>>> lang=ru
// Требование, названное неподдерживаемым или недостижимым, называет хотя бы один источник
// not: Такая оговорка без ссылки на источник отвергается
func (q Qualification) NamesSource() bool {
	return !slices.Contains([]string{ontology.CoverageUnsupported, ontology.CoverageUnreachable}, q.Status) || q.Sources > 0
}

// Lacks names the first part the qualification still needs.
func (q Qualification) Lacks() string {
	switch {
	case !q.HasRationale():
		return "a non-empty rationale"
	case !q.NamesProfile():
		return "a profile"
	case !q.NamesSource():
		return "at least one source_link"
	}
	return ""
}

// >>>>> lang=en
// Introduction is what a domain says about itself in its manifest.
//
// >>>>> lang=ru
// Introduction — что домен говорит о себе в манифесте.
type Introduction struct {
	Purpose  string
	Goals    []string
	Director string
}

// >>>>> lang=en
// The manifest of a domain states what the domain is for
// not: A manifest with a blank purpose is refused
//
// >>>>> lang=ru
// Манифест домена говорит, для чего этот домен
// not: Манифест с пустым назначением отвергается
func (i Introduction) HasPurpose() bool { return !isBlank(i.Purpose) }

// >>>>> lang=en
// The manifest of a domain states at least one goal
// not: A manifest with no goals, or only blank ones, is refused
//
// >>>>> lang=ru
// Манифест домена называет хотя бы одну цель
// not: Манифест без целей или только с пустыми целями отвергается
func (i Introduction) HasGoal() bool { return !isBlank(strings.Join(i.Goals, "")) }

// >>>>> lang=en
// The manifest of a domain names who directs it
// not: A manifest with a blank director is refused
//
// >>>>> lang=ru
// Манифест домена называет, кто им руководит
// not: Манифест, у которого директор не указан, отвергается
func (i Introduction) HasDirector() bool { return !isBlank(i.Director) }

// >>>>> lang=en
// MarkedPair is the pair a requirement's latest reading was made of, if any,
// and the pair as it is now.
//
// >>>>> lang=ru
// MarkedPair — пара, по которой сделано последнее прочтение требования, если оно есть, и та же пара сейчас.
type MarkedPair struct {
	Marked bool
	Read   string
	Now    string
}

// >>>>> lang=en
// A reading is current while the pair it read is unchanged, stale once the pair changed, and absent until one is recorded
//
// >>>>> lang=ru
// Прочтение текущее, пока прочитанная пара не изменилась, устарело, как только она изменилась, и отсутствует, пока ни одного не записано
func (p MarkedPair) State() ReadingState {
	switch {
	case !p.Marked:
		return ReadingAbsent
	case p.Read == p.Now:
		return ReadingCurrent
	}
	return ReadingStale
}

// ReadingState is what MarkedPair.State answers.
type ReadingState string

const (
	// >>>>> lang=en
	// NONE
	//
	// >>>>> lang=ru
	// отсутствует (NONE)
	ReadingAbsent ReadingState = "NONE"
	// >>>>> lang=en
	// CURRENT
	//
	// >>>>> lang=ru
	// текущее (CURRENT)
	ReadingCurrent ReadingState = "CURRENT"
	// >>>>> lang=en
	// STALE
	//
	// >>>>> lang=ru
	// устарело (STALE)
	ReadingStale ReadingState = "STALE"
)

// >>>>> lang=en
// Acceptance is the latest acceptance entry of a requirement, the pair it names
// and the pair as it is now.
//
// >>>>> lang=ru
// Acceptance — последняя запись о приёмке требования, пара, которую она называет, и та же пара сейчас.
type Acceptance struct {
	State string
	Named string
	Now   string
}

// >>>>> lang=en
// The latest acceptance, when signed, holds while it names the current pair and reads as changed otherwise; when it is not signed, or there is none, the rule is not accepted
//
// >>>>> lang=ru
// Последняя подписанная приёмка держится, пока называет текущую пару, а иначе читается как изменённая; если она не подписана или её нет, правило не принято
func (a Acceptance) Standing() AcceptanceStanding {
	if a.State != ontology.GateSignoffStateSigned {
		return AcceptanceMissing
	}
	if a.Named == a.Now {
		return AcceptanceHeld
	}
	return AcceptanceOutdated
}

// AcceptanceStanding is what Acceptance.Standing answers.
type AcceptanceStanding string

const (
	// >>>>> lang=en
	// not accepted
	//
	// >>>>> lang=ru
	// не принято
	AcceptanceMissing AcceptanceStanding = "not accepted"
	// >>>>> lang=en
	// accepted
	//
	// >>>>> lang=ru
	// принято
	AcceptanceHeld AcceptanceStanding = "accepted"
	// >>>>> lang=en
	// changed since accepted
	//
	// >>>>> lang=ru
	// изменено после приёмки
	AcceptanceOutdated AcceptanceStanding = "changed since accepted"
)
