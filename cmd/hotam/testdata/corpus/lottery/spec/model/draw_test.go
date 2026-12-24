package model

import (
	"fmt"
	"testing"

	"lottery-spec/hotamspec"
)

func c(id string) hotamspec.Evidence {
	return hotamspec.WithCase(hotamspec.CaseContext{ID: id, Operation: "draw", Target: "lottery"})
}

func TestDrawWinner(t *testing.T) {
	hotamspec.Fact(t, Draw{Seed: 42, Tickets: 100}.Winner, 62, c("seed-42"), hotamspec.WithInput(Draw{Seed: 42, Tickets: 100}))
	hotamspec.Fact(t, Draw{Seed: 2026, Tickets: 100}.Winner, 37, c("seed-2026"), hotamspec.WithInput(Draw{Seed: 2026, Tickets: 100}))
	hotamspec.Fact(t, Draw{Seed: 1, Tickets: 100}.Winner, 100, c("seed-1-last-ticket"), hotamspec.WithInput(Draw{Seed: 1, Tickets: 100}))
	hotamspec.Fact(t, Draw{Seed: 7, Tickets: 1}.Winner, 1, c("single-ticket"), hotamspec.WithInput(Draw{Seed: 7, Tickets: 1}))
}

func TestDrawReplayable(t *testing.T) {
	for _, seed := range []uint64{0, 1, 42, 1 << 40} {
		hotamspec.Holds(t, Draw{Seed: seed, Tickets: 1000}.Replayable, c(fmt.Sprintf("replay-seed-%d", seed)), hotamspec.WithInput(Draw{Seed: seed, Tickets: 1000}))
	}
}

func TestDrawWinnerInRange(t *testing.T) {
	hotamspec.Holds(t, Draw{Seed: 9, Tickets: 3}.WinnerInRange, c("three-tickets"), hotamspec.WithInput(Draw{Seed: 9, Tickets: 3}))
	hotamspec.Holds(t, Draw{Seed: 9, Tickets: 1_000_000}.WinnerInRange, c("a-million-tickets"), hotamspec.WithInput(Draw{Seed: 9, Tickets: 1_000_000}))
}
