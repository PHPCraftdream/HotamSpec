package model

import (
	"strconv"
	"testing"

	"pricing-spec/hotamspec"
)

func c(id string) hotamspec.Evidence {
	return hotamspec.WithCase(hotamspec.CaseContext{ID: id, Operation: "compute", Target: "pricing"})
}

func saleInput(s Sale) hotamspec.TypedValue {
	return hotamspec.Object(map[string]hotamspec.TypedValue{
		"amount_cents":  hotamspec.Integer(strconv.FormatInt(s.AmountCents, 10)),
		"rate_permille": hotamspec.Integer(strconv.FormatInt(s.RatePermille, 10)),
	})
}

func TestSaleTaxHalfUp(t *testing.T) {
	hotamspec.Fact(t, Sale{1000, 190}.TaxHalfUp, int64(190), c("halfup-whole"))
	hotamspec.Fact(t, Sale{0, 190}.TaxHalfUp, int64(0), c("halfup-zero-amount"))
	hotamspec.Fact(t, Sale{1000, 0}.TaxHalfUp, int64(0), c("halfup-zero-rate"))
	hotamspec.Fact(t, Sale{5, 500}.TaxHalfUp, int64(3), c("halfup-2.5-goes-up"))
	hotamspec.Fact(t, Sale{15, 100}.TaxHalfUp, int64(2), c("halfup-1.5-goes-up"))
	hotamspec.Fact(t, Sale{25, 100}.TaxHalfUp, int64(3), c("halfup-2.5b-goes-up"))
	hotamspec.Fact(t, Sale{4, 100}.TaxHalfUp, int64(0), c("halfup-0.4-down"))
	hotamspec.Fact(t, Sale{6, 100}.TaxHalfUp, int64(1), c("halfup-0.6-up"))
	hotamspec.Fact(t, Sale{-5, 500}.TaxHalfUp, int64(-3), c("halfup-refund-away-from-zero"))
}

func TestSaleTaxBankers(t *testing.T) {
	for _, tc := range []struct {
		id   string
		sale Sale
		want int64
	}{
		{"bankers-2.5-to-even-2", Sale{5, 500}, 2},
		{"bankers-1.5-to-even-2", Sale{15, 100}, 2},
		{"bankers-2.5b-to-even-2", Sale{25, 100}, 2},
		{"bankers-3.5-to-even-4", Sale{35, 100}, 4},
		{"bankers-0.4-down", Sale{4, 100}, 0},
		{"bankers-0.6-up", Sale{6, 100}, 1},
		{"bankers-whole", Sale{1000, 190}, 190},
		{"bankers-refund-to-even", Sale{-5, 500}, -2},
	} {
		hotamspec.Fact(t, tc.sale.TaxBankers, tc.want, c(tc.id), hotamspec.WithInput(saleInput(tc.sale)))
	}
}

func TestSaleRoundingModesAgree(t *testing.T) {
	hotamspec.Holds(t, Sale{1000, 190}.RoundingModesAgree, c("agree-whole-cents"))
	hotamspec.Holds(t, Sale{6, 100}.RoundingModesAgree, c("agree-not-a-half"))
	hotamspec.Holds(t, Sale{25, 100}.RoundingModesAgree, hotamspec.Expect(false), c("differ-2.5"))
	hotamspec.Holds(t, Sale{15, 100}.RoundingModesAgree, c("agree-1.5-odd-lower"))
}

func TestCountryVATPermille(t *testing.T) {
	hotamspec.Fact(t, Country("DE").VATPermille, int64(190), c("vat-de"))
	hotamspec.Fact(t, Country("FR").VATPermille, int64(200), c("vat-fr"))
	hotamspec.Fact(t, Country("HU").VATPermille, int64(270), c("vat-hu"))
	hotamspec.Fact(t, Country("LU").VATPermille, int64(170), c("vat-lu"))
	hotamspec.Fact(t, Country("SE").VATPermille, int64(250), c("vat-se"))
	hotamspec.Fact(t, Country("PL").VATPermille, int64(230), c("vat-pl"))
	hotamspec.Fact(t, Country("XX").VATPermille, int64(0), c("vat-unknown-zero"))
	hotamspec.Fact(t, Country("de").VATPermille, int64(0), c("vat-lowercase-unknown"))
}

func TestCountryVATError(t *testing.T) {
	hotamspec.Fact(t, Country("XX").VATError, ErrUnknownCountry, c("err-unknown"))
	hotamspec.Fact(t, Country("").VATError, ErrUnknownCountry, c("err-empty"))
	hotamspec.Fact(t, Country("DE").VATError, nil, c("err-none-for-known"))
}

func TestVATTableCountries(t *testing.T) {
	hotamspec.Fact(t, VATTable{}.Countries, []string{"DE", "DK", "ES", "FR", "HU", "IT", "LU", "NL", "PL", "SE"})
}

func TestVATTableNordic(t *testing.T) {
	hotamspec.Fact(t, VATTable{}.Nordic, map[string]int64{"SE": 250, "DK": 250})
}

func TestIBANValid(t *testing.T) {
	hotamspec.Holds(t, IBAN("DE89370400440532013000").Valid, c("iban-de-valid"))
	hotamspec.Holds(t, IBAN("GB82 WEST 1234 5698 7654 32").Valid, c("iban-gb-spaced-valid"))
	hotamspec.Holds(t, IBAN("nl91abna0417164300").Valid, c("iban-nl-lowercase-valid"))
	hotamspec.Holds(t, IBAN("DE89370400440532013001").Valid, hotamspec.Expect(false), c("iban-bad-checksum"))
	hotamspec.Holds(t, IBAN("DE8937040044053201300").Valid, hotamspec.Expect(false), c("iban-short-length"))
	hotamspec.Holds(t, IBAN("XX89370400440532013000").Valid, hotamspec.Expect(false), c("iban-unknown-country"))
	hotamspec.Holds(t, IBAN("DE").Valid, hotamspec.Expect(false), c("iban-too-short"))
	hotamspec.Holds(t, IBAN("DE8937040044053201300#").Valid, hotamspec.Expect(false), c("iban-stray-symbol"))
}

func TestIBANRejectReason(t *testing.T) {
	hotamspec.Fact(t, IBAN("DE89370400440532013000").RejectReason, "", c("reason-valid-empty"))
	hotamspec.Fact(t, IBAN("DE").RejectReason, "too short", c("reason-too-short"))
	hotamspec.Fact(t, IBAN("XX89370400440532013000").RejectReason, "unknown country", c("reason-unknown-country"))
	hotamspec.Fact(t, IBAN("DE8937040044053201300").RejectReason, "wrong length", c("reason-wrong-length"))
	hotamspec.Fact(t, IBAN("DE89370400440532013001").RejectReason, "bad checksum", c("reason-bad-checksum"))
}

func TestEmailCheck(t *testing.T) {
	hotamspec.Fact(t, Email("a@b.org").Check, Verdict{true, ""}, c("email-ok"))
	hotamspec.Fact(t, Email("a.b.org").Check, Verdict{false, "needs exactly one @"}, c("email-no-at"))
	hotamspec.Fact(t, Email("a@@b.org").Check, Verdict{false, "needs exactly one @"}, c("email-two-at"))
	hotamspec.Fact(t, Email("@b.org").Check, Verdict{false, "empty local part"}, c("email-empty-local"))
	hotamspec.Fact(t, Email("a@borg").Check, Verdict{false, "domain needs a dot inside"}, c("email-no-dot"))
}

func TestTitleSlug(t *testing.T) {
	hotamspec.Fact(t, Title("Hello World").Slug, "hello-world", c("slug-plain"))
	hotamspec.Fact(t, Title("  padded   words  ").Slug, "padded-words", c("slug-whitespace"))
	hotamspec.Fact(t, Title("Crème Brûlée").Slug, "creme-brulee", c("slug-accents"))
	hotamspec.Fact(t, Title("Straße nach Köln").Slug, "strasse-nach-koeln", c("slug-german"))
	hotamspec.Fact(t, Title("a -- b __ c").Slug, "a-b-c", c("slug-punctuation-runs"))
	hotamspec.Fact(t, Title("100% Pure!").Slug, "100-pure", c("slug-trailing-punct"))
	hotamspec.Fact(t, Title("日本語").Slug, "", c("slug-no-ascii-left"))
	hotamspec.Fact(t, Title("Tab\tand\nnewline").Slug, "tab-and-newline", c("slug-tab-newline"))
	hotamspec.Fact(t, Title("").Slug, "", c("slug-empty"))
}

func TestSplitShares(t *testing.T) {
	hotamspec.Fact(t, Split{100, 3}.Shares, []int64{34, 33, 33}, c("split-100-3"))
	hotamspec.Fact(t, Split{100, 4}.Shares, []int64{25, 25, 25, 25}, c("split-100-4-even"))
	hotamspec.Fact(t, Split{1, 3}.Shares, []int64{1, 0, 0}, c("split-1-3"))
	hotamspec.Fact(t, Split{0, 2}.Shares, []int64{0, 0}, c("split-zero-total"))
	hotamspec.Fact(t, Split{7, 1}.Shares, []int64{7}, c("split-single"))
	hotamspec.Fact(t, Split{5, 0}.Shares, []int64(nil), c("split-nobody-nil"))
}

func TestSplitSharesSumToTotal(t *testing.T) {
	hotamspec.Holds(t, Split{100, 3}.SharesSumToTotal, c("sum-100-3"))
	hotamspec.Holds(t, Split{99999, 7}.SharesSumToTotal, c("sum-99999-7"))
	hotamspec.Holds(t, Split{5, 0}.SharesSumToTotal, hotamspec.Expect(false), c("sum-nobody"))
}

func TestSplitError(t *testing.T) {
	hotamspec.Fact(t, Split{100, 0}.SplitError, ErrNoParticipants, c("splerr-zero"))
	hotamspec.Fact(t, Split{100, -2}.SplitError, ErrNoParticipants, c("splerr-negative"))
	hotamspec.Fact(t, Split{100, 3}.SplitError, nil, c("splerr-fine"))
}

func TestTextParsed(t *testing.T) {
	hotamspec.Fact(t, Text("12.50 EUR").Parsed, Money{1250, "EUR"}, c("parse-decimal"))
	hotamspec.Fact(t, Text("7 USD").Parsed, Money{700, "USD"}, c("parse-whole"))
	hotamspec.Fact(t, Text("0.5 EUR").Parsed, Money{50, "EUR"}, c("parse-one-decimal"))
	hotamspec.Fact(t, Text("garbage").Parsed, Money{}, c("parse-garbage-zero"))
}

func TestTextParseError(t *testing.T) {
	hotamspec.Fact(t, Text("garbage").ParseError, ErrBadAmount, c("perr-garbage"))
	hotamspec.Fact(t, Text("1.234 EUR").ParseError, ErrBadAmount, c("perr-three-decimals"))
	hotamspec.Fact(t, Text("ten EUR").ParseError, ErrBadAmount, c("perr-amount-not-a-number"))
	hotamspec.Fact(t, Text("12.50 EUR").ParseError, nil, c("perr-none"))
}

func TestConversionConverted(t *testing.T) {
	hotamspec.Fact(t, Conversion{100, 0.5}.Converted, 50.0, c("conv-half"))
}

func TestConversionRoundTrip(t *testing.T) {
	hotamspec.Holds(t, Conversion{100.10, 0.92}.RoundTripWithinTolerance, c("rt-typical"))
	hotamspec.Holds(t, Conversion{1e9, 1.0823}.RoundTripWithinTolerance, c("rt-large"))
	hotamspec.Holds(t, Conversion{0.1, 3}.RoundTripWithinTolerance, c("rt-float-noise"))
	hotamspec.Holds(t, Conversion{1, 0}.RoundTripWithinTolerance, hotamspec.Expect(false), c("rt-zero-rate-nan"))
}
