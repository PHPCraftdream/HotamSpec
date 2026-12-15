package model

import "errors"

// State is where an order currently is in its life.
type State string

const (
	Created   State = "Created"
	Paid      State = "Paid"
	Shipped   State = "Shipped"
	Delivered State = "Delivered"
	Cancelled State = "Cancelled"
)

// Op is an operation that a customer or the warehouse can ask of an order.
type Op string

const (
	OpPay     Op = "Pay"
	OpShip    Op = "Ship"
	OpDeliver Op = "Deliver"
	OpCancel  Op = "Cancel"
)

// Discount rule: 10 percent off a subtotal strictly above the threshold.
const (
	DiscountThresholdCents = 10000
	DiscountPercent        = 10
)

var (
	ErrNotPayable     = errors.New("order cannot be paid in its current state or stock")
	ErrNotShippable   = errors.New("order cannot be shipped unless paid")
	ErrNotDeliverable = errors.New("order cannot be delivered unless shipped")
	ErrNotCancellable = errors.New("order cannot be cancelled once shipped or finished")
	ErrUnknownOp      = errors.New("unknown operation")
)

// Line is one product on an order: a quantity at a unit price in cents.
type Line struct {
	SKU       string
	Qty       int
	UnitCents int
}

// Line price in cents: quantity times unit price
func (l Line) TotalCents() int { return l.Qty * l.UnitCents }

// Order is the customer's basket plus its life-cycle state.
type Order struct {
	State State
	Lines []Line
}

// Subtotal in cents: the sum of all line prices
func (o Order) SubtotalCents() int { return sumLines(o.Lines) }

// Discount in cents: 10 percent of a subtotal above 10000 cents, rounded down
func (o Order) DiscountCents() int { return discountOf(o.SubtotalCents()) }

// Order total in cents: the subtotal minus the discount
func (o Order) TotalCents() int { return o.SubtotalCents() - o.DiscountCents() }

// An order is final once it is delivered or cancelled
// not: An order that is created, paid or shipped is not final
func (o Order) IsFinal() bool { return o.State == Delivered || o.State == Cancelled }

func sumLines(ls []Line) int {
	n := 0
	for _, l := range ls {
		n += l.TotalCents()
	}
	return n
}

func discountOf(subtotal int) int {
	if subtotal <= DiscountThresholdCents {
		return 0
	}
	return subtotal * DiscountPercent / 100
}

// Inventory is the units available to sell, per product.
type Inventory map[string]int

func (inv Inventory) covers(ls []Line) bool {
	need := map[string]int{}
	for _, l := range ls {
		need[l.SKU] += l.Qty
	}
	for sku, n := range need {
		if inv[sku] < n {
			return false
		}
	}
	return true
}

func (inv Inventory) with(ls []Line, sign int) Inventory {
	out := Inventory{}
	for k, v := range inv {
		out[k] = v
	}
	for _, l := range ls {
		out[l.SKU] += sign * l.Qty
	}
	return out
}

// Shop is an order together with the stock it draws on and its money trail.
type Shop struct {
	Order         Order
	Stock         Inventory
	Probe         string // the product whose stock a question is about
	ChargedCents  int
	RefundedCents int
	Refusals      int
}

// An order can be paid only while it is created and every line is in stock
// not: An order that is not created, or whose stock is short, cannot be paid
func (s Shop) CanPay() bool { return s.Order.State == Created && s.Stock.covers(s.Order.Lines) }

// An order can be shipped only after it is paid
// not: An order that is not paid cannot be shipped
func (s Shop) CanShip() bool { return s.Order.State == Paid }

// An order can be delivered only after it is shipped
// not: An order that is not shipped cannot be delivered
func (s Shop) CanDeliver() bool { return s.Order.State == Shipped }

// An order can be cancelled only before it ships
// not: An order that has shipped or is final cannot be cancelled
func (s Shop) CanCancel() bool { return s.Order.State == Created || s.Order.State == Paid }

// Pay charges the full order total and reserves the stock of every line.
func (s Shop) Pay() (Shop, error) {
	if !s.CanPay() {
		return s.refused(), ErrNotPayable
	}
	s.Order.State = Paid
	s.ChargedCents += s.Order.TotalCents()
	s.Stock = s.Stock.with(s.Order.Lines, -1)
	return s, nil
}

// Ship hands a paid order to the carrier.
func (s Shop) Ship() (Shop, error) {
	if !s.CanShip() {
		return s.refused(), ErrNotShippable
	}
	s.Order.State = Shipped
	return s, nil
}

// Deliver closes a shipped order.
func (s Shop) Deliver() (Shop, error) {
	if !s.CanDeliver() {
		return s.refused(), ErrNotDeliverable
	}
	s.Order.State = Delivered
	return s, nil
}

// Cancel stops an unshipped order; if it was paid it refunds the full amount and releases the stock.
func (s Shop) Cancel() (Shop, error) {
	if !s.CanCancel() {
		return s.refused(), ErrNotCancellable
	}
	if s.Order.State == Paid {
		s.RefundedCents += s.ChargedCents
		s.Stock = s.Stock.with(s.Order.Lines, +1)
	}
	s.Order.State = Cancelled
	return s, nil
}

func (s Shop) refused() Shop { s.Refusals++; return s }

func (s Shop) apply(op Op) (Shop, error) {
	switch op {
	case OpPay:
		return s.Pay()
	case OpShip:
		return s.Ship()
	case OpDeliver:
		return s.Deliver()
	case OpCancel:
		return s.Cancel()
	}
	return s, ErrUnknownOp
}

func first(s Shop, _ error) Shop { return s }

// Units of the probed product still available after a successful payment
func (s Shop) UnitsLeftAfterPay() int { return first(s.Pay()).Stock[s.Probe] }

// Cents charged by a successful payment: the full order total
func (s Shop) ChargedAfterPay() int { return first(s.Pay()).ChargedCents }

// Units of the probed product available again after the order is cancelled
func (s Shop) UnitsLeftAfterCancel() int { return first(s.Cancel()).Stock[s.Probe] }

// Cents refunded when the order is cancelled
func (s Shop) RefundAfterCancel() int { return first(s.Cancel()).RefundedCents }

// Units of the probed product available after a payment that is refused
func (s Shop) UnitsLeftAfterRefusedPay() int { return first(s.Pay()).Stock[s.Probe] }

// Journey is one fixed sequence of operations tried, in order, on a shop.
type Journey struct {
	Start Shop
	Ops   []Op
}

func (j Journey) run() Shop {
	s := j.Start
	for _, op := range j.Ops {
		s = first(s.apply(op))
	}
	return s
}

// State the order is in after the whole sequence of operations
func (j Journey) FinalState() State { return j.run().Order.State }

// Cents charged to the customer after the whole sequence
func (j Journey) ChargedCents() int { return j.run().ChargedCents }

// Cents refunded to the customer after the whole sequence
func (j Journey) RefundedCents() int { return j.run().RefundedCents }

// Number of operations refused during the sequence
func (j Journey) RefusedOps() int { return j.run().Refusals }

// Units of the probed product available after the whole sequence
func (j Journey) UnitsLeft() int { return j.run().Stock[j.Start.Probe] }

// HappyPath is an order that is paid, shipped and delivered in turn.
type HappyPath struct{ Shop Shop }

// State of an order after it is paid, shipped and delivered in turn
func (h HappyPath) FinalState() State {
	return Journey{h.Shop, []Op{OpPay, OpShip, OpDeliver}}.FinalState()
}

// CancelAfterPay is an order that is paid and then cancelled before it ships.
type CancelAfterPay struct{ Shop Shop }

// Cents refunded when a paid order is cancelled before shipping
func (c CancelAfterPay) Refund() int {
	return Journey{c.Shop, []Op{OpPay, OpCancel}}.RefundedCents()
}
