package model

import "math/rand/v2"

// Draw picks a winning ticket. Randomness enters only through the seed, a
// field, so every draw can be replayed and every case is reproducible.
type Draw struct {
	Seed    uint64
	Tickets int
}

// The winning ticket number of a draw, between 1 and the number of tickets
func (d Draw) Winner() int { return rand.New(rand.NewPCG(d.Seed, d.Seed)).IntN(d.Tickets) + 1 }

// The same seed always draws the same winner
// not: Two draws with the same seed drew different winners
//
//hotam:invariant
func (d Draw) Replayable() bool { return d.Winner() == d.Winner() }

// The winning number always lies between 1 and the number of tickets
// not: The winning number fell outside the tickets sold
//
//hotam:invariant
func (d Draw) WinnerInRange() bool { return d.Winner() >= 1 && d.Winner() <= d.Tickets }
