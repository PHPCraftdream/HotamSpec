package model

// Counter counts upward from a start value.
type Counter struct{ Value int }

// >>>>> lang=en
// The next value of a counter is one more than its current value
//
// >>>>> lang=ru
// Следующее значение счётчика на единицу больше текущего
func (c Counter) Next() int { return c.Value + 1 }
