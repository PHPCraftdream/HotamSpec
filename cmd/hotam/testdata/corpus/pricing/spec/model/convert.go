package model

import "math"

// Conversion turns an amount of one currency into another at a rate.
type Conversion struct {
	Amount float64
	Rate   float64
}

// Converted amount: the amount times the rate
func (c Conversion) Converted() float64 { return c.Amount * c.Rate }

// Converting there and back at the inverse rate returns the original amount within one millionth
// not: Converting there and back drifts from the original amount by one millionth or more
func (c Conversion) RoundTripWithinTolerance() bool {
	back := c.Converted() * (1 / c.Rate)
	return math.Abs(back-c.Amount) < 1e-6
}
