package model

// Parcel is one shipment of an order: the order total in cents, the weight in
// grams and whether the customer chose express delivery. Each method below is
// one point of the analyst's task in spec/sources/, linked to it in
// spec/requirements.go.
type Parcel struct {
	OrderCents int
	Grams      int
	Express    bool
}

// Delivery is free for an order of 50 dollars or more, unless it is express
// not: An order under 50 dollars, or an express one, pays for delivery
func (p Parcel) FreeDelivery() bool { return !p.Express && p.OrderCents >= 5000 }

// Delivery costs 5 dollars, express adds 10 dollars, and a free delivery costs nothing
func (p Parcel) DeliveryCents() int {
	if p.FreeDelivery() {
		return 0
	}
	if p.Express {
		return 500 + 1000
	}
	return 500
}

// A parcel heavier than 30 kilograms cannot be shipped
// not: A parcel of 30 kilograms or less can be shipped
func (p Parcel) TooHeavy() bool { return p.Grams > 30000 }
