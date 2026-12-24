package model

import (
	"fmt"
	"testing"

	"calendar-spec/hotamspec"
)

func c(id string) hotamspec.Evidence {
	return hotamspec.WithCase(hotamspec.CaseContext{ID: id, Operation: "query", Target: "calendar"})
}

// TestYearIsLeap is a large table of cases: forty years, each its own case.
func TestYearIsLeap(t *testing.T) {
	leap := map[int]bool{}
	for _, n := range []int{4, 8, 400, 1600, 1996, 2000, 2004, 2008, 2012, 2016, 2020, 2024, 2028, 2400, 2800, 4000} {
		leap[n] = true
	}
	for _, n := range []int{
		1, 2, 3, 4, 8, 100, 200, 300, 400, 1600, 1700, 1800, 1900, 1996, 1997, 1998, 1999, 2000, 2001, 2002,
		2003, 2004, 2008, 2012, 2016, 2020, 2021, 2022, 2023, 2024, 2025, 2026, 2028, 2100, 2200, 2300, 2400, 2500, 2800, 4000,
	} {
		hotamspec.Holds(t, Year{n}.IsLeap, hotamspec.Expect(leap[n]), c(fmt.Sprintf("year-%d", n)), hotamspec.WithInput(Year{n}))
	}
}

// TestMonthOfYearDays covers every month of a common year and of a leap year.
func TestMonthOfYearDays(t *testing.T) {
	common := []int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	for i, want := range common {
		hotamspec.Fact(t, MonthOfYear{Year{2026}, i + 1}.Days, want, c(fmt.Sprintf("2026-%02d", i+1)), hotamspec.WithInput(MonthOfYear{Year{2026}, i + 1}))
		if i == 1 {
			want = 29
		}
		hotamspec.Fact(t, MonthOfYear{Year{2024}, i + 1}.Days, want, c(fmt.Sprintf("2024-%02d", i+1)), hotamspec.WithInput(MonthOfYear{Year{2024}, i + 1}))
	}
}
