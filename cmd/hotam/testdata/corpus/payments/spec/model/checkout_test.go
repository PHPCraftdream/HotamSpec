package model

import (
	"testing"

	"payments-spec/hotamspec"
)

// The payment provider's possible answers, as stand-ins for the real service.
type accepting struct{}

func (accepting) Charge(int) error { return nil }

type declining struct{}

func (declining) Charge(int) error { return ErrDeclined }

// limited accepts a charge up to its limit.
type limited struct{ MaxCents int }

func (l limited) Charge(cents int) error {
	if cents > l.MaxCents {
		return ErrDeclined
	}
	return nil
}

func c(id string) hotamspec.Evidence {
	return hotamspec.WithCase(hotamspec.CaseContext{ID: id, Operation: "pay", Target: "checkout"})
}

func TestCheckoutPaid(t *testing.T) {
	hotamspec.Holds(t, Checkout{accepting{}, 500}.Paid, c("provider-accepts"), hotamspec.WithInput(Checkout{accepting{}, 500}))
	hotamspec.Holds(t, Checkout{declining{}, 500}.Paid, hotamspec.Expect(false), c("provider-declines"), hotamspec.WithInput(Checkout{declining{}, 500}))
	hotamspec.Holds(t, Checkout{limited{1000}, 1000}.Paid, c("at-the-card-limit"), hotamspec.WithInput(Checkout{limited{1000}, 1000}))
	hotamspec.Holds(t, Checkout{limited{1000}, 1001}.Paid, hotamspec.Expect(false), c("over-the-card-limit"), hotamspec.WithInput(Checkout{limited{1000}, 1001}))
}

func TestCheckoutMessage(t *testing.T) {
	hotamspec.Fact(t, Checkout{accepting{}, 500}.Message, "Thank you, your payment went through", c("message-paid"), hotamspec.WithInput(Checkout{accepting{}, 500}))
	hotamspec.Fact(t, Checkout{declining{}, 500}.Message, "Your card was declined, please try another one", c("message-declined"), hotamspec.WithInput(Checkout{declining{}, 500}))
}
