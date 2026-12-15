package model

// Sale is an amount in cents taxed at a rate in permille (190 = 19.0 percent).
type Sale struct {
	AmountCents  int64
	RatePermille int64
}

// divRound divides n by d (d > 0) rounding half away from zero when halfEven is false,
// and half to even when halfEven is true.
func divRound(n, d int64, halfEven bool) int64 {
	neg := n < 0
	if neg {
		n = -n
	}
	q, r := n/d, n%d
	switch {
	case 2*r > d:
		q++
	case 2*r == d:
		if !halfEven || q%2 == 1 {
			q++
		}
	}
	if neg {
		return -q
	}
	return q
}

// Tax in cents, rounded half up (a half cent goes away from zero)
func (s Sale) TaxHalfUp() int64 { return divRound(s.AmountCents*s.RatePermille, 1000, false) }

// Tax in cents, rounded half to even (banker's rounding)
func (s Sale) TaxBankers() int64 { return divRound(s.AmountCents*s.RatePermille, 1000, true) }

// Half-up and banker's rounding agree unless the tax lands exactly on a half cent
// not: Half-up and banker's rounding differ on an exact half cent whose lower cent is even
func (s Sale) RoundingModesAgree() bool { return s.TaxHalfUp() == s.TaxBankers() }
