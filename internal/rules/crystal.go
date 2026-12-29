package rules

import (
	"regexp"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// >>>>> lang=en
// Placement is a requirement's status and whether it describes the framework's own machinery.
//
// >>>>> lang=ru
// Placement — статус требования и то, описывает ли оно внутренние механизмы фреймворка.
type Placement struct {
	Status   string
	Plumbing bool
}

// >>>>> lang=en
// The constitution index holds the settled requirements that are not framework plumbing
// not: An unsettled or plumbing requirement is not in the constitution index
//
// >>>>> lang=ru
// В указатель конституции входят утверждённые требования, кроме внутренних механизмов фреймворка
// not: Неутверждённого требования и требования о внутренних механизмах в указателе конституции нет
func (p Placement) IsIndexed() bool { return p.isSettled() && !p.Plumbing }

// >>>>> lang=en
// A settled requirement of framework plumbing is listed on the framework invariants page
// not: An unsettled or business requirement is not on the framework invariants page
//
// >>>>> lang=ru
// Утверждённое требование о внутренних механизмах фреймворка перечислено на странице его инвариантов
// not: Неутверждённого и делового требования на странице инвариантов фреймворка нет
func (p Placement) IsFrameworkInvariant() bool { return p.isSettled() && p.Plumbing }

func (p Placement) isSettled() bool { return p.Status == ontology.StatusSETTLED }

// >>>>> lang=en
// Rejection is a requirement's status, its recorded why and the requirements replacing it.
//
// >>>>> lang=ru
// Rejection — статус требования, записанное обоснование и требования, которые его заменяют.
type Rejection struct {
	Status     string
	Why        string
	Successors []string
}

// >>>>> lang=en
// A rejected requirement with a recorded replacement qualifies for the short list of recently rejected ones
// not: A requirement not rejected, or with no recorded replacement, does not qualify
//
// >>>>> lang=ru
// Отклонённое требование с записанной заменой годится для короткого списка недавно отклонённых
// not: Неотклонённое требование или требование без записанной замены для него не годится
func (r Rejection) IsSurfaced() bool {
	return r.Status == ontology.StatusREJECTED && (len(r.Successors) > 0 || r.HasReplacesMarker())
}

// HasReplacesMarker finds "REJECTED - REPLACES" written with any dash.
func (r Rejection) HasReplacesMarker() bool { return replacesMarker.MatchString(r.Why) }

var replacesMarker = regexp.MustCompile(`REJECTED\s*(?:—|–|--|-)\s*REPLACES`)

// >>>>> lang=en
// Discard is the status of a requirement.
//
// >>>>> lang=ru
// Discard — статус требования.
type Discard struct {
	Status string
}

// >>>>> lang=en
// The history keeps every rejected requirement
// not: A requirement that was not rejected is not part of the history
//
// >>>>> lang=ru
// История хранит каждое отклонённое требование
// not: Требование, которое не отклоняли, в историю не входит
func (d Discard) IsHistory() bool { return d.Status == ontology.StatusREJECTED }

// >>>>> lang=en
// Ruling is the lifecycle text of a conflict.
//
// >>>>> lang=ru
// Ruling — текст жизненного цикла конфликта.
type Ruling struct {
	Lifecycle string
}

// >>>>> lang=en
// The history lists every conflict that now stands decided or parked
// not: A conflict neither decided nor parked is not part of the history
//
// >>>>> lang=ru
// История перечисляет каждый конфликт, который сейчас решён или отложен
// not: Конфликт, который не решён и не отложен, в историю не входит
func (r Ruling) IsHistory() bool { return r.IsDecided() || r.IsParked() }

func (r Ruling) IsDecided() bool {
	return strings.HasPrefix(r.Lifecycle, ontology.ConflictDECIDEDPrefix)
}

func (r Ruling) IsParked() bool {
	return strings.HasPrefix(r.Lifecycle, ontology.ConflictREVISITPrefix)
}
