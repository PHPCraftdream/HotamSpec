package mirror

import (
	"strings"
	"testing"
)

// The shop probe hid its discount rule in a helper: the atom read
// `return discountOf(o.SubtotalCents())`, so a reader saw neither the threshold
// nor the rate, and editing the helper left a recorded reading CURRENT.
const shopSrc = `package p

import "strings"

type Order struct{ Cents int }

// Subtotal in cents
func (o Order) SubtotalCents() int { return o.Cents }

// Discount in cents: 10 percent of a subtotal above 10000 cents
func (o Order) DiscountCents() int { return discountOf(o.SubtotalCents()) }

func discountOf(subtotal int) int {
	if subtotal <= threshold() {
		return 0
	}
	return subtotal / 10
}

func threshold() int { return len(strings.Repeat("x", 10000)) }

func unrelated() int { return 7 }
`

func TestPairShowsHelpersButNotOtherAtoms(t *testing.T) {
	root := writeSrc(t, shopSrc)
	_, parts, err := Pair(root, "discount", []string{"p.go:Order.DiscountCents"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var helpers []string
	for _, p := range parts {
		if p.Label == "helper" {
			helpers = append(helpers, p.Ref)
		}
	}
	if strings.Join(helpers, ",") != "p.go:discountOf,p.go:threshold" {
		t.Fatalf("helpers = %v, want discountOf then threshold (and not the SubtotalCents atom, nor strings.Repeat, nor unrelated)", helpers)
	}
}

func TestPairGoesStaleWhenAHelperChanges(t *testing.T) {
	refs := []string{"p.go:Order.DiscountCents"}
	base, _, err := Pair(writeSrc(t, shopSrc), "discount", refs, nil)
	if err != nil {
		t.Fatal(err)
	}
	edited, _, err := Pair(writeSrc(t, strings.Replace(shopSrc, "subtotal / 10", "subtotal / 5", 1)), "discount", refs, nil)
	if err != nil {
		t.Fatal(err)
	}
	if edited == base {
		t.Fatal("editing a helper the atom calls must change the pair hash")
	}
	unchanged, _, err := Pair(writeSrc(t, strings.Replace(shopSrc, "return 7", "return 8", 1)), "discount", refs, nil)
	if err != nil {
		t.Fatal(err)
	}
	if unchanged != base {
		t.Fatal("editing a function the atom never reaches must not change the pair hash")
	}
}
