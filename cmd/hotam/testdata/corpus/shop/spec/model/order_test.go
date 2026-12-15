package model

import (
	"testing"

	"shop-spec/hotamspec"
)

func c(id string, in any) hotamspec.Evidence {
	return hotamspec.WithCase(hotamspec.CaseContext{ID: id, Operation: "query", Target: "order"})
}

func ci(id string, in any) []hotamspec.Evidence {
	return []hotamspec.Evidence{c(id, in), hotamspec.WithInput(in)}
}

var (
	pen   = Line{SKU: "pen", Qty: 2, UnitCents: 150}        // 300
	desk  = Line{SKU: "desk", Qty: 1, UnitCents: 12000}     // 12000
	ink   = Line{SKU: "ink", Qty: 3, UnitCents: 500}        // 1500
	small = Order{State: Created, Lines: []Line{pen, ink}}  // 1800
	big   = Order{State: Created, Lines: []Line{desk, pen}} // 12300 -> disc 1230 -> 11070
)

func stocked(o Order, penUnits int) Shop {
	return Shop{Order: o, Stock: Inventory{"pen": penUnits, "desk": 5, "ink": 9}, Probe: "pen"}
}

func TestLineTotal(t *testing.T) {
	hotamspec.Fact(t, pen.TotalCents, 300, c("line-two-pens", pen))
	hotamspec.Fact(t, Line{Qty: 0, UnitCents: 99}.TotalCents, 0, c("line-zero-qty", nil))
}

func TestOrderSubtotal(t *testing.T) {
	hotamspec.Fact(t, small.SubtotalCents, 1800, c("subtotal-two-lines", nil))
	hotamspec.Fact(t, Order{}.SubtotalCents, 0, c("subtotal-empty", nil))
}

func TestOrderDiscount(t *testing.T) {
	hotamspec.Fact(t, Order{Lines: []Line{{"x", 1, 10000}}}.DiscountCents, 0, c("discount-at-threshold", nil))
	hotamspec.Fact(t, Order{Lines: []Line{{"x", 1, 10001}}}.DiscountCents, 1000, c("discount-just-over", nil))
	hotamspec.Fact(t, big.DiscountCents, 1230, c("discount-big", nil))
	hotamspec.Fact(t, Order{Lines: []Line{{"x", 1, 10005}}}.DiscountCents, 1000, c("discount-rounds-down", nil))
}

func TestOrderTotal(t *testing.T) {
	hotamspec.Fact(t, small.TotalCents, 1800, c("total-small-no-discount", nil))
	hotamspec.Fact(t, big.TotalCents, 11070, c("total-big-discounted", nil))
}

func TestOrderIsFinal(t *testing.T) {
	hotamspec.Holds(t, Order{State: Delivered}.IsFinal, c("final-delivered", nil))
	hotamspec.Holds(t, Order{State: Cancelled}.IsFinal, c("final-cancelled", nil))
	hotamspec.Holds(t, Order{State: Shipped}.IsFinal, hotamspec.Expect(false), c("final-shipped-not", nil))
	hotamspec.Holds(t, Order{State: Paid}.IsFinal, hotamspec.Expect(false), c("final-paid-not", nil))
	hotamspec.Holds(t, Order{State: Created}.IsFinal, hotamspec.Expect(false), c("final-created-not", nil))
}

func TestShopCanPay(t *testing.T) {
	hotamspec.Holds(t, stocked(small, 5).CanPay, c("pay-created-in-stock", nil))
	hotamspec.Holds(t, stocked(small, 1).CanPay, hotamspec.Expect(false), c("pay-short-stock", nil))
	paid := small
	paid.State = Paid
	hotamspec.Holds(t, stocked(paid, 5).CanPay, hotamspec.Expect(false), c("pay-twice", nil))
}

func TestShopCanShip(t *testing.T) {
	p, u := small, small
	p.State = Paid
	hotamspec.Holds(t, stocked(p, 5).CanShip, c("ship-paid", nil))
	hotamspec.Holds(t, stocked(u, 5).CanShip, hotamspec.Expect(false), c("ship-unpaid", nil))
}

func TestShopCanDeliver(t *testing.T) {
	s, p := small, small
	s.State, p.State = Shipped, Paid
	hotamspec.Holds(t, stocked(s, 5).CanDeliver, c("deliver-shipped", nil))
	hotamspec.Holds(t, stocked(p, 5).CanDeliver, hotamspec.Expect(false), c("deliver-unshipped", nil))
}

func TestShopCanCancel(t *testing.T) {
	cr, pd, sh, dl := small, small, small, small
	pd.State, sh.State, dl.State = Paid, Shipped, Delivered
	hotamspec.Holds(t, stocked(cr, 5).CanCancel, c("cancel-created", nil))
	hotamspec.Holds(t, stocked(pd, 5).CanCancel, c("cancel-paid", nil))
	hotamspec.Holds(t, stocked(sh, 5).CanCancel, hotamspec.Expect(false), c("cancel-shipped", nil))
	hotamspec.Holds(t, stocked(dl, 5).CanCancel, hotamspec.Expect(false), c("cancel-delivered", nil))
}

func paidShop() Shop { s := stocked(small, 5); return first(s.Pay()) }

func TestShopChargedAfterPay(t *testing.T) {
	hotamspec.Fact(t, stocked(big, 5).ChargedAfterPay, 11070, c("charge-discounted-total", nil))
}

func TestShopUnitsLeftAfterPay(t *testing.T) {
	hotamspec.Fact(t, stocked(small, 5).UnitsLeftAfterPay, 3, c("reserve-two-of-five", nil))
}

func TestShopUnitsLeftAfterRefusedPay(t *testing.T) {
	// ink is plentiful but pens are short: nothing may be reserved at all
	short := stocked(small, 1)
	short.Probe = "ink"
	hotamspec.Fact(t, short.UnitsLeftAfterRefusedPay, 9, c("refused-pay-reserves-nothing", nil))
}

func TestShopRefundAfterCancel(t *testing.T) {
	hotamspec.Fact(t, paidShop().RefundAfterCancel, 1800, c("refund-paid-cancel", nil))
	hotamspec.Fact(t, stocked(small, 5).RefundAfterCancel, 0, c("refund-unpaid-cancel", nil))
}

func TestShopUnitsLeftAfterCancel(t *testing.T) {
	hotamspec.Fact(t, paidShop().UnitsLeftAfterCancel, 5, c("release-paid-cancel", nil))
}

func j(ops ...Op) Journey { return Journey{Start: stocked(small, 5), Ops: ops} }

func in(ops ...Op) hotamspec.Evidence {
	items := make([]hotamspec.TypedValue, 0, len(ops))
	for _, o := range ops {
		items = append(items, hotamspec.Text(string(o)))
	}
	return hotamspec.WithInput(hotamspec.Object(map[string]hotamspec.TypedValue{
		"order":  hotamspec.Text("2 pens at 150, 3 inks at 500, created"),
		"stock":  hotamspec.Text("5 pens, 9 inks"),
		"orders": hotamspec.Array(items),
	}))
}

func TestJourneyFinalState(t *testing.T) {
	hotamspec.Fact(t, j(OpPay, OpShip, OpDeliver).FinalState, Delivered, c("seq-happy", nil), in(OpPay, OpShip, OpDeliver))
	hotamspec.Fact(t, j(OpPay, OpCancel).FinalState, Cancelled, c("seq-pay-cancel", nil), in(OpPay, OpCancel))
	hotamspec.Fact(t, j(OpPay, OpShip, OpCancel).FinalState, Shipped, c("seq-cancel-after-ship-refused", nil), in(OpPay, OpShip, OpCancel))
	hotamspec.Fact(t, j(OpCancel, OpPay).FinalState, Cancelled, c("seq-cancel-then-pay-refused", nil), in(OpCancel, OpPay))
	hotamspec.Fact(t, j(OpShip, OpPay).FinalState, Paid, c("seq-ship-before-pay-refused", nil), in(OpShip, OpPay))
	hotamspec.Fact(t, j(OpDeliver).FinalState, Created, c("seq-all-refused-stays-created", nil), in(OpDeliver))
	s := hotamspec.NewScenario(t, "R-journey-final-state", "Cancelling after shipping is refused")
	s.Given("a paid and shipped order", "state", Shipped)
	s.When("the customer asks to cancel")
	s.Then("the order stays Shipped", j(OpPay, OpShip, OpCancel).FinalState() == Shipped)
}

func TestJourneyChargedCents(t *testing.T) {
	hotamspec.Fact(t, j(OpPay, OpPay).ChargedCents, 1800, c("seq-double-pay-charged-once", nil), in(OpPay, OpPay))
	hotamspec.Fact(t, j(OpPay, OpCancel, OpPay).ChargedCents, 1800, c("seq-repay-after-cancel-refused", nil), in(OpPay, OpCancel, OpPay))
	hotamspec.Fact(t, j(OpPay, OpShip, OpDeliver).ChargedCents, 1800, c("seq-delivered-charged-once", nil), in(OpPay, OpShip, OpDeliver))
}

func TestJourneyRefundedCents(t *testing.T) {
	hotamspec.Fact(t, j(OpPay, OpCancel).RefundedCents, 1800, c("seq-refund-full", nil), in(OpPay, OpCancel))
	hotamspec.Fact(t, j(OpPay, OpCancel, OpCancel).RefundedCents, 1800, c("seq-no-double-refund", nil), in(OpPay, OpCancel, OpCancel))
	hotamspec.Fact(t, j(OpPay, OpShip, OpCancel).RefundedCents, 0, c("seq-no-refund-after-ship", nil), in(OpPay, OpShip, OpCancel))
	hotamspec.Fact(t, j(OpCancel, OpPay).RefundedCents, 0, c("seq-no-refund-unpaid", nil), in(OpCancel, OpPay))
	hotamspec.Fact(t, j(OpPay, OpShip, OpDeliver, OpCancel).RefundedCents, 0, c("seq-no-refund-after-delivery", nil), in(OpPay, OpShip, OpDeliver, OpCancel))
}

func TestJourneyRefusedOps(t *testing.T) {
	hotamspec.Fact(t, j(OpPay, OpPay).RefusedOps, 1, c("seq-refused-double-pay", nil), in(OpPay, OpPay))
	hotamspec.Fact(t, j(OpPay, OpShip, OpDeliver).RefusedOps, 0, c("seq-refused-none", nil), in(OpPay, OpShip, OpDeliver))
	hotamspec.Fact(t, j(OpPay, OpShip, OpCancel).RefusedOps, 1, c("seq-refused-cancel-after-ship", nil), in(OpPay, OpShip, OpCancel))
	hotamspec.Fact(t, j(OpPay, OpDeliver).RefusedOps, 1, c("seq-refused-deliver-before-ship", nil), in(OpPay, OpDeliver))
	hotamspec.Fact(t, j(OpPay, Op("Teleport")).RefusedOps, 0, c("seq-unknown-op-not-counted", nil), in(OpPay, Op("Teleport")))
}

func TestJourneyUnitsLeft(t *testing.T) {
	jj := j(OpPay, OpCancel)
	jj.Start.Probe = "pen"
	hotamspec.Fact(t, jj.UnitsLeft, 5, c("seq-stock-restored", nil))
	delivered := j(OpPay, OpShip, OpDeliver)
	delivered.Start.Probe = "pen"
	hotamspec.Fact(t, delivered.UnitsLeft, 3, c("seq-stock-taken-by-delivery", nil))
}
