package model

import (
	"testing"

	"library-spec/hotamspec"
)

func c(id string) hotamspec.Evidence {
	return hotamspec.WithCase(hotamspec.CaseContext{ID: id, Operation: "query", Target: "library", Producer: "model"})
}

func TestBookAvailable(t *testing.T) {
	hotamspec.Fact(t, Book{Copies: 3, OnLoan: 1}.Available, 2, c("available-one-out"), hotamspec.WithInput(Book{Copies: 3, OnLoan: 1}))
	hotamspec.Fact(t, Book{Copies: 3, OnLoan: 3}.Available, 0, c("available-none-left"), hotamspec.WithInput(Book{Copies: 3, OnLoan: 3}))
}

func TestBookCanBeBorrowed(t *testing.T) {
	hotamspec.Holds(t, Book{Copies: 2, OnLoan: 1}.CanBeBorrowed, c("borrowable-copy-left"), hotamspec.WithInput(Book{Copies: 2, OnLoan: 1}))
	hotamspec.Holds(t, Book{Copies: 2, OnLoan: 2}.CanBeBorrowed, hotamspec.Expect(false), c("borrowable-shelf-empty"), hotamspec.WithInput(Book{Copies: 2, OnLoan: 2}))
}

func TestMemberMayBorrow(t *testing.T) {
	hotamspec.Holds(t, Member{Loans: 2}.MayBorrow, c("member-under-limit"), hotamspec.WithInput(Member{Loans: 2}))
	hotamspec.Holds(t, Member{Loans: 3}.MayBorrow, hotamspec.Expect(false), c("member-at-limit"), hotamspec.WithInput(Member{Loans: 3}))
	hotamspec.Holds(t, Member{Loans: 0, FinesCents: 5}.MayBorrow, hotamspec.Expect(false), c("member-owes-fine"), hotamspec.WithInput(Member{Loans: 0, FinesCents: 5}))
}

func TestLoanFeeCents(t *testing.T) {
	hotamspec.Fact(t, Loan{DaysLate: 0}.FeeCents, 0, c("fee-on-time"), hotamspec.WithInput(Loan{DaysLate: 0}))
	hotamspec.Fact(t, Loan{DaysLate: 4}.FeeCents, 100, c("fee-four-days"), hotamspec.WithInput(Loan{DaysLate: 4}))
	hotamspec.Fact(t, Loan{DaysLate: 400}.FeeCents, 1000, c("fee-capped"), hotamspec.WithInput(Loan{DaysLate: 400}))
}

func TestDeskGrants(t *testing.T) {
	hotamspec.Holds(t, Desk{Member{Loans: 1}, Book{Copies: 1}}.Grants, c("grant-both-ok"), hotamspec.WithInput(Desk{Member{Loans: 1}, Book{Copies: 1}}))
	hotamspec.Holds(t, Desk{Member{Loans: 3}, Book{Copies: 1}}.Grants, hotamspec.Expect(false), c("grant-member-at-limit"), hotamspec.WithInput(Desk{Member{Loans: 3}, Book{Copies: 1}}))
	hotamspec.Holds(t, Desk{Member{Loans: 1}, Book{Copies: 1, OnLoan: 1}}.Grants, hotamspec.Expect(false), c("grant-no-copy"), hotamspec.WithInput(Desk{Member{Loans: 1}, Book{Copies: 1, OnLoan: 1}}))
}
