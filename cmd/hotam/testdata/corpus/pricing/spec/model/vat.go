package model

import (
	"errors"
	"sort"
)

// ErrUnknownCountry is returned for a country code that is not in the VAT table.
var ErrUnknownCountry = errors.New("unknown country")

var vatPermille = map[string]int64{
	"DE": 190, "FR": 200, "ES": 210, "IT": 220, "NL": 210,
	"PL": 230, "SE": 250, "DK": 250, "HU": 270, "LU": 170,
}

// Country is an ISO 3166 alpha-2 code.
type Country string

// vatLookup is the table lookup: rate and error travel together.
type vatLookup struct {
	Rate int64
	Err  error
}

func lookupVAT(c Country) vatLookup {
	r, ok := vatPermille[string(c)]
	if !ok {
		return vatLookup{Err: ErrUnknownCountry}
	}
	return vatLookup{Rate: r}
}

// Standard VAT rate of a country in permille
func (c Country) VATPermille() int64 { return lookupVAT(c).Rate }

// Looking up the VAT rate of a country outside the table fails with the unknown-country error
func (c Country) VATError() error { return lookupVAT(c).Err }

// VATTable is the whole country-to-rate table.
type VATTable struct{}

// Countries covered by the VAT table, in alphabetical order
func (VATTable) Countries() []string { return sortedKeys(vatPermille) }

func sortedKeys(m map[string]int64) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Reduced view of the VAT table: the Nordic countries and their rates in permille
func (VATTable) Nordic() map[string]int64 {
	return map[string]int64{"SE": vatPermille["SE"], "DK": vatPermille["DK"]}
}
