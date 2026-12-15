// Requirements of this domain that are NOT self-executing atoms: prose and
// roadmap-debt claims, plus REJECTED history. Executable atoms live in
// model/*.go and are discovered from tests.
package spec

import hotamontology "clinic-spec/hotamontology"

var Requirements = hotamontology.New[hotamontology.Requirement]()

var order = 0

func prose(r hotamontology.Requirement) {
	order++
	r.DeclOrder = order
	r.Status = firstNonEmpty(r.Status, "SETTLED")
	r.Enforcement = "PROSE"
	r.EnforcedBy = []string{}
	r.Relations = append([]hotamontology.Relation{}, r.Relations...)
	if r.Assumptions == nil {
		r.Assumptions = []string{}
	}
	r.CreatedAt = "2026-12-14"
	if r.Status == "SETTLED" {
		r.SettledAt = "2026-12-14"
	}
	Requirements.MustRegister(r.ID, r)
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func init() {
	prose(hotamontology.Requirement{
		ID: "R-privacy-health-data-lawful-basis", Owner: "dpo", Enforceability: "INHERENTLY_PROSE",
		Claim:      "Processing of patient health data MUST rest on a lawful basis under the data-protection law, clause on special-category data.",
		Why:        "Legal obligation; breach is a regulatory offence.",
		SourceRefs: []string{"GDPR Art. 9(2)(h)", "clinic-policy/privacy-v3.pdf section 4"},
	})
	prose(hotamontology.Requirement{
		ID: "R-perf-booking-response-p95", Owner: "clinic-admin", Enforceability: "ENFORCEABLE",
		BlockedOn:   "load-test harness for the booking API (not built yet)",
		Claim:       "Booking requests MUST be answered in under 200 ms at the 95th percentile.",
		Why:         "Reception staff book while the patient is on the phone.",
		Assumptions: []string{"A-peak-load-under-30-rps"},

		SourceRefs: []string{"sla-2026-q4.md line 12"},
	})
	prose(hotamontology.Requirement{
		ID: "R-accessibility-wcag-aa", Status: "DRAFT", Owner: "patient-advocate", Enforceability: "ENFORCEABLE",
		Claim:      "The booking screens MUST meet WCAG 2.1 level AA.",
		Why:        "Many patients are elderly or use assistive technology.",
		SourceRefs: []string{"accessibility-statement-2026.md"},
	})
	prose(hotamontology.Requirement{
		ID: "R-audit-retention-10-years", Owner: "clinic-admin", Enforceability: "INHERENTLY_PROSE",
		Claim:      "Every access to an appointment record MUST be kept in the audit log for 10 years.",
		Why:        "Medical-records regulation requires a decade of traceability.",
		SourceRefs: []string{"health-records-act section 12"},
	})
	prose(hotamontology.Requirement{
		ID: "R-privacy-retain-nothing", Owner: "dpo", Enforceability: "INHERENTLY_PROSE",
		Claim:      "Personal data of a patient MUST NOT be retained after the appointment is completed.",
		Why:        "Data minimisation: keep nothing that is not needed.",
		SourceRefs: []string{"GDPR Art. 5(1)(c)(e)"},
	})
	prose(hotamontology.Requirement{
		ID: "R-staff-verify-identity-by-phone", Owner: "clinic-admin", Enforceability: "INHERENTLY_PROSE",
		Claim:       "Reception staff MUST verify the caller's identity by phone before changing an appointment.",
		Why:         "Human process; prevents impersonation.",
		Assumptions: []string{"A-patient-has-reachable-phone"},

		SourceRefs: []string{"reception-handbook.md section 3"},
	})
	prose(hotamontology.Requirement{
		ID: "R-booking-patient-last-minute", Status: "REJECTED", Owner: "patient-advocate", Enforceability: "ENFORCEABLE",
		Claim:      "A patient MUST be able to book an appointment up to 5 minutes before its start.",
		Why:        "REJECTED — REPLACES R-booking-urgent-by-phone: director decision on conflict C-af120c26 keeps the 24h self-service lead; shorter notice goes by phone.",
		SourceRefs: []string{"patient-survey-2026-10.md"},
	})
	prose(hotamontology.Requirement{
		ID: "R-appointment-phone-only-booking", Status: "REJECTED", Owner: "clinic-admin", Enforceability: "INHERENTLY_PROSE",
		Claim:      "Appointments can ONLY be booked by phone.",
		Why:        "REJECTED — REPLACES R-appointment-online-booking: patients must be able to book without a phone call.",
		SourceRefs: []string{"reception-handbook.md section 1"},
	})
	prose(hotamontology.Requirement{
		ID: "R-appointment-online-booking", Owner: "patient-advocate", Enforceability: "INHERENTLY_PROSE",
		Claim:      "Patients can book an appointment online without a phone call.",
		Why:        "Replaces the phone-only reception process.",
		Relations:  []hotamontology.Relation{{Kind: "replaces", Target: "R-appointment-phone-only-booking"}},
		SourceRefs: []string{"patient-survey-2026-10.md"},
	})
	prose(hotamontology.Requirement{
		ID: "R-booking-urgent-by-phone", Owner: "clinic-admin", Enforceability: "INHERENTLY_PROSE",
		Claim:      "A booking less than 24 hours ahead MUST go through reception by phone.",
		Why:        "Director decision on conflict C-af120c26.",
		Relations:  []hotamontology.Relation{{Kind: "replaces", Target: "R-booking-patient-last-minute"}},
		SourceRefs: []string{"director-decision-2026-12-14.md"},
	})
}
