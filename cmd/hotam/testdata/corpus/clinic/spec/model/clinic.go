package model

// Policy is the clinic's scheduling policy (all times in minutes or hours as named).
type Policy struct{}

// DefaultPolicy returns the policy in force.
func DefaultPolicy() Policy { return Policy{} }

// Appointment slot length in minutes
func (p Policy) SlotMinutes() int { return 20 }

// Appointment can be cancelled free of charge until this many hours before the start
func (p Policy) CancelWindowHours() int { return 24 }

// Patients may book at most this many days ahead
func (p Policy) MaxAdvanceDays() int { return 90 }

// A booking request is accepted only at least this many hours before the start
func (p Policy) MinBookingLeadHours() int { return 24 }

// Appointment is one booked slot of one doctor; times are absolute minutes.
type Appointment struct {
	Doctor   string
	StartMin int
	Minutes  int
}

// EndMin is the first minute after the appointment.
func (a Appointment) EndMin() int { return a.StartMin + a.Minutes }

// Pair is two appointments considered together.
type Pair struct{ A, B Appointment }

// Two appointments of the same doctor overlap when their time ranges intersect
// not: Two appointments of different doctors, or back to back, do not overlap
func (p Pair) Overlap() bool {
	return p.A.Doctor == p.B.Doctor && p.A.StartMin < p.B.EndMin() && p.B.StartMin < p.A.EndMin()
}

// Request is a patient action on an appointment at a moment (minutes, same clock as the appointment).
type Request struct {
	Appt   Appointment
	NowMin int
}

// A cancellation is free only when made at least the cancellation window before the start
// not: A cancellation inside the cancellation window is not free
func (r Request) CancelIsFree() bool {
	return r.Appt.StartMin-r.NowMin >= DefaultPolicy().CancelWindowHours()*60
}

// A booking is accepted only when made at least the minimum lead before the start and within the advance horizon
// not: A booking made too late or too far ahead is refused
func (r Request) BookingAccepted() bool {
	lead := r.Appt.StartMin - r.NowMin
	return lead >= DefaultPolicy().MinBookingLeadHours()*60 && lead <= DefaultPolicy().MaxAdvanceDays()*24*60
}
