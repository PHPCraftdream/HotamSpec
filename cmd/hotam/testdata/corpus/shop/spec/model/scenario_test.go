package model

import (
	"testing"

	"shop-spec/hotamspec"
)

func TestHappyPathScenario(t *testing.T) {
	h := HappyPath{stocked(big, 5)}
	hotamspec.Fact(t, h.FinalState, Delivered)
	s := hotamspec.NewScenario(t, "R-happy-path-final-state", "An order is paid, shipped and delivered")
	sh := h.Shop
	s.Given("a created order of a desk and two pens, with five pens in stock", "total_cents", big.TotalCents())
	var err error
	s.When("the customer pays")
	sh, err = sh.Pay()
	s.Then("payment is accepted", err == nil)
	s.Eq("order state", sh.Order.State, Paid)
	s.Eq("cents charged", sh.ChargedCents, 11070)
	s.When("the warehouse ships it")
	sh, err = sh.Ship()
	s.Then("shipping is accepted", err == nil)
	s.When("the carrier delivers it")
	sh, err = sh.Deliver()
	s.Then("delivery is accepted", err == nil)
	s.Eq("final state", sh.Order.State, Delivered)
	s.Then("the order is final", sh.Order.IsFinal())
}

func TestCancelAfterPayScenario(t *testing.T) {
	ca := CancelAfterPay{stocked(small, 5)}
	hotamspec.Fact(t, ca.Refund, 1800)
	s := hotamspec.NewScenario(t, "R-cancel-after-pay-refund", "A paid order is cancelled and refunded in full")
	sh := ca.Shop
	s.Given("a created order of two pens and three inks, with five pens in stock", "total_cents", small.TotalCents())
	s.When("the customer pays")
	sh, _ = sh.Pay()
	s.Eq("pens left", sh.Stock["pen"], 3)
	s.When("the customer cancels before shipping")
	sh, err := sh.Cancel()
	s.Then("cancellation is accepted", err == nil)
	s.Eq("order state", sh.Order.State, Cancelled)
	s.Eq("cents refunded", sh.RefundedCents, 1800)
	s.Eq("pens left", sh.Stock["pen"], 5)
	s.When("the customer tries to pay again")
	_, err = sh.Pay()
	s.Then("payment is refused", err == ErrNotPayable)
}
