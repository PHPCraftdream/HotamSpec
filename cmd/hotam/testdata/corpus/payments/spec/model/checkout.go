package model

import "errors"

// ErrDeclined is what the payment provider answers when it refuses a card.
var ErrDeclined = errors.New("card declined")

// Gateway is the port to the external payment provider. The domain never
// talks to the real provider: each case supplies the provider's answer.
type Gateway interface {
	Charge(cents int) error
}

// Checkout charges an amount through the payment provider.
type Checkout struct {
	Gateway     Gateway
	AmountCents int
}

// A checkout is paid only when the payment provider accepts the charge
// not: A checkout is not paid when the payment provider refuses the charge
func (c Checkout) Paid() bool { return c.Gateway.Charge(c.AmountCents) == nil }

// The message the customer sees after paying
func (c Checkout) Message() string {
	if c.Paid() {
		return "Thank you, your payment went through"
	}
	return "Your card was declined, please try another one"
}
