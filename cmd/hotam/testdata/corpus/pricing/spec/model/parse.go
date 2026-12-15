package model

import (
	"errors"
	"strconv"
	"strings"
)

// ErrBadAmount is returned for text that is not a money amount.
var ErrBadAmount = errors.New("bad amount")

// Money is a parsed amount.
type Money struct {
	Cents    int64
	Currency string
}

// Text is a money amount as typed, like "12.50 EUR".
type Text string

type parsed struct {
	Money Money
	Err   error
}

func parseMoney(s string) parsed {
	f := strings.Fields(s)
	if len(f) != 2 {
		return parsed{Err: ErrBadAmount}
	}
	whole, frac, _ := strings.Cut(f[0], ".")
	if len(frac) > 2 {
		return parsed{Err: ErrBadAmount}
	}
	for len(frac) < 2 {
		frac += "0"
	}
	w, err1 := strconv.ParseInt(whole, 10, 64)
	c, err2 := strconv.ParseInt(frac, 10, 64)
	if err1 != nil || err2 != nil {
		return parsed{Err: ErrBadAmount}
	}
	return parsed{Money: Money{Cents: w*100 + c, Currency: f[1]}}
}

// Parsed money: the amount in cents and its currency code
func (x Text) Parsed() Money { return parseMoney(string(x)).Money }

// Text that is not an amount and a currency fails with the bad-amount error
func (x Text) ParseError() error { return parseMoney(string(x)).Err }
