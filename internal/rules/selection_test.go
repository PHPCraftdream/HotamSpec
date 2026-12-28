package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestSelectionIsConfident(t *testing.T) {
	resolved := Selection{Enforcers: []string{"TestShip"}}
	unnamed := Selection{}
	partial := Selection{Enforcers: []string{"TestShip", "check_gone"}, Unresolved: []string{"check_gone"}}
	canon.Holds(t, resolved.IsConfident, yes("selection-resolved", resolved)...)
	canon.Holds(t, unnamed.IsConfident, no("selection-no-enforcers", unnamed)...)
	canon.Holds(t, partial.IsConfident, no("selection-one-unresolved", partial)...)
}
