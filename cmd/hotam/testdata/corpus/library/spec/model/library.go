package model

// MaxLoans is the per-member limit on simultaneous loans.
const MaxLoans = 3

// FeePerDayCents and FeeCapCents define the late fee.
const (
	FeePerDayCents = 25
	FeeCapCents    = 1000
)

// Book is a title held by the library in a number of physical copies.
type Book struct {
	Copies int
	OnLoan int
}

// Copies currently on the shelf
func (b Book) Available() int { return b.Copies - b.OnLoan }

// A book can be borrowed only while at least one copy is on the shelf
// not: A book with no copy on the shelf cannot be borrowed
func (b Book) CanBeBorrowed() bool { return b.Available() > 0 }

// Member is a person who may borrow books.
type Member struct {
	Loans      int
	FinesCents int
}

// A member may borrow only while holding fewer than the loan limit and owing no fines
// not: A member at the loan limit or owing a fine may not borrow
func (m Member) MayBorrow() bool { return m.Loans < MaxLoans && m.FinesCents == 0 }

// Loan is one borrowed copy, late by some number of days (zero if on time).
type Loan struct {
	DaysLate int
}

// Late fee in cents
func (l Loan) FeeCents() int {
	fee := l.DaysLate * FeePerDayCents
	if fee > FeeCapCents {
		return FeeCapCents
	}
	return fee
}

// Desk is the counter where one member asks to borrow one book.
type Desk struct {
	Member Member
	Book   Book
}

// A loan is granted only when the member may borrow and the book can be borrowed
// not: A loan is refused when the member may not borrow or the book cannot be borrowed
func (d Desk) Grants() bool { return d.Member.MayBorrow() && d.Book.CanBeBorrowed() }
