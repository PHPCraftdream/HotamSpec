// Stakeholders of the clinic domain. Owners of requirements and the
// resolver are distinct people (R-resolver-distinct-from-owners).
package spec

import hotamontology "clinic-spec/hotamontology"

var Stakeholders = hotamontology.New[hotamontology.Stakeholder]()

func init() {
	for i, s := range []hotamontology.Stakeholder{
		{ID: "clinic-admin", Name: "Clinic administrator", Domain: "clinic"},
		{ID: "patient-advocate", Name: "Patient representative", Domain: "clinic"},
		{ID: "dpo", Name: "Data protection officer", Domain: "clinic"},
		{ID: "doctor-lead", Name: "Lead doctor", Domain: "clinic"},
		{ID: "clinic-director", Name: "Clinic director (conflict resolver)", Domain: "clinic"},
	} {
		s.DeclOrder = i + 1
		Stakeholders.MustRegister(s.ID, s)
	}
}
