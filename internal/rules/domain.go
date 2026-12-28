package rules

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

// Jurisdiction is a check of a graph and what the graph's domain declares.
type Jurisdiction struct {
	FrameworkOnly bool
	SelfHosting   bool
}

// A check of the framework's own machinery runs only on a graph whose domain declares it models the framework itself
// not: A check of the framework's own machinery stays silent on any other domain
func (j Jurisdiction) IsInForce() bool { return !j.FrameworkOnly || j.SelfHosting }

// ClaimAuthority is what a domain declares about where requirement texts come from.
type ClaimAuthority struct {
	Atoms          bool
	FullDiscipline bool
	ScenarioClaims bool
}

// The text of a requirement is held to what its proof produces in a domain of self-executing atoms, or in a full-discipline domain that takes claims from scenarios
// not: Full discipline alone, or scenario claims without it, leave the text as written
func (a ClaimAuthority) IsBinding() bool { return a.Atoms || (a.FullDiscipline && a.ScenarioClaims) }

// Body is the size of the code of an atom or of its helper.
type Body struct {
	Statements int
	Depth      int
}

// The strict shape holds a body to five statements, nested ones counted, and to one level of branching
// not: A sixth statement, or a branch inside a branch, breaks the strict shape
func (b Body) FitsStrictSize() bool { return b.FitsStatements() && b.FitsDepth() }

func (b Body) FitsStatements() bool { return b.Statements <= BodyMaxStatements }

func (b Body) FitsDepth() bool { return b.Depth <= BodyMaxBranchDepth }

// The limits of the strict shape.
const (
	BodyMaxStatements  = 5
	BodyMaxBranchDepth = 1
)

// Citation is what the implemented_by of a requirement cites: code that can run and bare types.
type Citation struct {
	Status         string
	FullDiscipline bool
	Runnable       int
	Types          int
}

// A settled requirement of a full-discipline domain does not cite bare types alone as its implementation
// not: A settled requirement that cites types and no function or method is refused
func (c Citation) HasRunnableCode() bool { return c.Runnable > 0 || c.Types == 0 || !c.isPromised() }

func (c Citation) isPromised() bool { return c.FullDiscipline && c.Status == ontology.StatusSETTLED }
