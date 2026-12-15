package model

// Year is a year of the Gregorian calendar.
type Year struct{ N int }

// A year is a leap year when it divides by 4, except centuries, which must divide by 400
// not: A year that does not divide by 4, or a century that does not divide by 400, is not a leap year
func (y Year) IsLeap() bool { return y.N%4 == 0 && (y.N%100 != 0 || y.N%400 == 0) }

// MonthOfYear is one month of a given year.
type MonthOfYear struct {
	Year  Year
	Month int
}

var monthDays = [13]int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

// Number of days in a month: February has 29 in a leap year
func (m MonthOfYear) Days() int {
	if m.Month == 2 && m.Year.IsLeap() {
		return 29
	}
	return monthDays[m.Month]
}
