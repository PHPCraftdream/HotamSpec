package model

import "errors"

// ErrNoParticipants is returned when a total is split among fewer than one person.
var ErrNoParticipants = errors.New("cannot split among fewer than one person")

// Split is a total in cents shared among a number of people.
type Split struct {
	TotalCents int64
	Ways       int
}

func splitShares(total int64, ways int) ([]int64, error) {
	if ways < 1 {
		return nil, ErrNoParticipants
	}
	base, rem := total/int64(ways), total%int64(ways)
	out := make([]int64, ways)
	for i := range out {
		out[i] = base
		if int64(i) < rem {
			out[i]++
		}
	}
	return out, nil
}

// Shares in cents: everyone gets the rounded-down share and the leftover cents go one each to the first people
func (s Split) Shares() []int64 { v, _ := splitShares(s.TotalCents, s.Ways); return v }

// The shares always add up to the total
// not: The shares do not add up to the total
func (s Split) SharesSumToTotal() bool {
	var sum int64
	for _, v := range s.Shares() {
		sum += v
	}
	return sum == s.TotalCents
}

// Splitting among fewer than one person fails with the no-participants error
func (s Split) SplitError() error { _, err := splitShares(s.TotalCents, s.Ways); return err }
