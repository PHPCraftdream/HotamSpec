package diagnose

import (
	"fmt"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// atomShapeDebtShown bounds how many marked atoms the advisory names.
const atomShapeDebtShown = 3

// AtomShapeDebtSignals returns one advisory when a domain that declared
// atom_shape:"strict" marks atoms or helpers `//hotam:composite <reason>`:
// each is exempt from the strict shape, so a reader cannot check it at a
// glance, and the debt must stay visible rather than silent.
func AtomShapeDebtSignals(g *ontology.Graph) []Signal {
	debt := gate.AtomShapeDebt(g)
	if len(debt) == 0 {
		return nil
	}
	shown := debt
	more := ""
	if len(shown) > atomShapeDebtShown {
		shown = shown[:atomShapeDebtShown]
		more = fmt.Sprintf("; and %d more", len(debt)-atomShapeDebtShown)
	}
	return []Signal{{
		Source:   "diagnose",
		Priority: PAdvisory,
		Check:    "atom_shape_debt",
		Target:   "atom-shape-debt",
		Message: fmt.Sprintf("%d atom(s) or helper(s) are marked //hotam:composite under atom_shape \"strict\", so a reader cannot check them against their phrase at a glance: %s%s",
			len(debt), strings.Join(shown, "; "), more),
	}}
}
