package model

import (
	"testing"

	"parcels-spec/hotamspec"
)

func c(id string) hotamspec.Evidence {
	return hotamspec.WithCase(hotamspec.CaseContext{ID: id, Operation: "query", Target: "parcel"})
}

func TestParcelFreeDelivery(t *testing.T) {
	hotamspec.Holds(t, Parcel{OrderCents: 5000}.FreeDelivery, c("free-from-50-dollars"), hotamspec.WithInput(Parcel{OrderCents: 5000}))
	hotamspec.Holds(t, Parcel{OrderCents: 4999}.FreeDelivery, hotamspec.Expect(false), c("paid-under-50-dollars"), hotamspec.WithInput(Parcel{OrderCents: 4999}))
	hotamspec.Holds(t, Parcel{OrderCents: 9000, Express: true}.FreeDelivery, hotamspec.Expect(false), c("express-never-free"), hotamspec.WithInput(Parcel{OrderCents: 9000, Express: true}))
}

func TestParcelDeliveryCents(t *testing.T) {
	hotamspec.Fact(t, Parcel{OrderCents: 4999}.DeliveryCents, 500, c("standard-costs-5-dollars"), hotamspec.WithInput(Parcel{OrderCents: 4999}))
	hotamspec.Fact(t, Parcel{OrderCents: 4999, Express: true}.DeliveryCents, 1500, c("express-adds-10-dollars"), hotamspec.WithInput(Parcel{OrderCents: 4999, Express: true}))
	hotamspec.Fact(t, Parcel{OrderCents: 9000, Express: true}.DeliveryCents, 1500, c("express-paid-over-50-dollars"), hotamspec.WithInput(Parcel{OrderCents: 9000, Express: true}))
	hotamspec.Fact(t, Parcel{OrderCents: 5000}.DeliveryCents, 0, c("free-costs-nothing"), hotamspec.WithInput(Parcel{OrderCents: 5000}))
}

func TestParcelTooHeavy(t *testing.T) {
	hotamspec.Holds(t, Parcel{Grams: 30001}.TooHeavy, c("over-30-kg-refused"), hotamspec.WithInput(Parcel{Grams: 30001}))
	hotamspec.Holds(t, Parcel{Grams: 30000}.TooHeavy, hotamspec.Expect(false), c("exactly-30-kg-ships"), hotamspec.WithInput(Parcel{Grams: 30000}))
}
