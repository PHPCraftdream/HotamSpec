package model

import (
	"testing"

	"clinic-spec/hotamspec"
)

func TestPolicySlotMinutes(t *testing.T) {
	hotamspec.Fact(t, DefaultPolicy().SlotMinutes, 20)
}

func TestPolicyCancelWindowHours(t *testing.T) {
	hotamspec.Fact(t, DefaultPolicy().CancelWindowHours, 24)
}

func TestPolicyMaxAdvanceDays(t *testing.T) {
	hotamspec.Fact(t, DefaultPolicy().MaxAdvanceDays, 90)
}

func TestPolicyMinBookingLeadHours(t *testing.T) {
	hotamspec.Fact(t, DefaultPolicy().MinBookingLeadHours, 24)
}

func c(id string) hotamspec.Evidence {
	return hotamspec.WithCase(hotamspec.CaseContext{ID: id, Operation: "query", Target: "clinic", Producer: "model"})
}

func TestPairOverlap(t *testing.T) {
	hotamspec.Holds(t, Pair{Appointment{"dr-a", 100, 20}, Appointment{"dr-a", 110, 20}}.Overlap, c("overlap-partial"), hotamspec.WithInput(Pair{Appointment{"dr-a", 100, 20}, Appointment{"dr-a", 110, 20}}))
	hotamspec.Holds(t, Pair{Appointment{"dr-a", 100, 20}, Appointment{"dr-a", 120, 20}}.Overlap, hotamspec.Expect(false), c("overlap-back-to-back"), hotamspec.WithInput(Pair{Appointment{"dr-a", 100, 20}, Appointment{"dr-a", 120, 20}}))
	hotamspec.Holds(t, Pair{Appointment{"dr-a", 100, 20}, Appointment{"dr-b", 100, 20}}.Overlap, hotamspec.Expect(false), c("overlap-other-doctor"), hotamspec.WithInput(Pair{Appointment{"dr-a", 100, 20}, Appointment{"dr-b", 100, 20}}))
}

func TestRequestCancelIsFree(t *testing.T) {
	a := Appointment{"dr-a", 10000, 20}
	hotamspec.Holds(t, Request{a, 10000 - 25*60}.CancelIsFree, c("cancel-25h-before"), hotamspec.WithInput(Request{a, 10000 - 25*60}))
	hotamspec.Holds(t, Request{a, 10000 - 24*60}.CancelIsFree, c("cancel-exactly-24h"), hotamspec.WithInput(Request{a, 10000 - 24*60}))
	hotamspec.Holds(t, Request{a, 10000 - 23*60}.CancelIsFree, hotamspec.Expect(false), c("cancel-23h-before"), hotamspec.WithInput(Request{a, 10000 - 23*60}))
}

func TestRequestBookingAccepted(t *testing.T) {
	a := Appointment{"dr-a", 200000, 20}
	hotamspec.Holds(t, Request{a, 200000 - 48*60}.BookingAccepted, c("book-2-days-ahead"), hotamspec.WithInput(Request{a, 200000 - 48*60}))
	hotamspec.Holds(t, Request{a, 200000 - 5}.BookingAccepted, hotamspec.Expect(false), c("book-5-min-before"), hotamspec.WithInput(Request{a, 200000 - 5}))
	hotamspec.Holds(t, Request{a, 200000 - 91*24*60}.BookingAccepted, hotamspec.Expect(false), c("book-91-days-ahead"), hotamspec.WithInput(Request{a, 200000 - 91*24*60}))
}
