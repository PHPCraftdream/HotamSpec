package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestShelfIsInContents(t *testing.T) {
	contents := []string{"parcels", "fees"}
	listed := Shelf{Topic: "fees", Listed: contents}
	typo := Shelf{Topic: "fee", Listed: contents}
	lost := Shelf{Listed: contents}
	canon.Holds(t, listed.IsInContents, yes("shelf-listed-topic", listed)...)
	canon.Holds(t, typo.IsInContents, no("shelf-unlisted-topic", typo)...)
	canon.Holds(t, lost.IsInContents, no("shelf-no-topic", lost)...)
}
