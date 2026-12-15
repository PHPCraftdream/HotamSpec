package model

import "strings"

// IBAN is an account number as typed by a user.
type IBAN string

var ibanLength = map[string]int{"DE": 22, "GB": 22, "FR": 27, "NL": 18, "ES": 24}

// Verdict is a validation outcome with the reason it was reached.
type Verdict struct {
	OK     bool
	Reason string
}

func normIBAN(s string) string { return strings.ToUpper(strings.ReplaceAll(s, " ", "")) }

func mod97(s string) int {
	rem := 0
	for _, ch := range s[4:] + s[:4] {
		switch {
		case ch >= '0' && ch <= '9':
			rem = (rem*10 + int(ch-'0')) % 97
		case ch >= 'A' && ch <= 'Z':
			rem = (rem*100 + int(ch-'A') + 10) % 97
		default:
			return -1
		}
	}
	return rem
}

func checkIBAN(i IBAN) Verdict {
	s := normIBAN(string(i))
	if len(s) < 4 {
		return Verdict{false, "too short"}
	}
	want, ok := ibanLength[s[:2]]
	if !ok {
		return Verdict{false, "unknown country"}
	}
	if len(s) != want {
		return Verdict{false, "wrong length"}
	}
	if mod97(s) != 1 {
		return Verdict{false, "bad checksum"}
	}
	return Verdict{true, ""}
}

// An IBAN is valid when its country is known, its length matches the country and its mod-97 checksum is 1
// not: An IBAN with an unknown country, a wrong length or a bad checksum is invalid
func (i IBAN) Valid() bool { return checkIBAN(i).OK }

// The reason an IBAN is rejected, empty when it is valid
func (i IBAN) RejectReason() string { return checkIBAN(i).Reason }

// Email is an address as typed by a user.
type Email string

// Email check result: an address needs exactly one at sign, a non-empty local part and a dotted domain
func (e Email) Check() Verdict {
	s := string(e)
	if strings.Count(s, "@") != 1 {
		return Verdict{false, "needs exactly one @"}
	}
	local, domain, _ := strings.Cut(s, "@")
	if local == "" {
		return Verdict{false, "empty local part"}
	}
	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return Verdict{false, "domain needs a dot inside"}
	}
	return Verdict{true, ""}
}
