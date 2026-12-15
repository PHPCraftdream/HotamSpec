// Stakeholders of the parcels domain. The shop owner owns the delivery rules;
// the analyst who sent the task resolves questions about them and accepts each
// rule as shown, and owns none of them (R-resolver-distinct-from-owners).
package spec

import hotamontology "parcels-spec/hotamontology"

var Stakeholders = hotamontology.New[hotamontology.Stakeholder]()

func init() {
	for i, s := range []hotamontology.Stakeholder{
		{ID: "owner", Name: "Shop owner", Domain: "parcels"},
		{ID: "analyst", Name: "Analyst who sent the task (resolver)", Domain: "parcels"},
	} {
		s.DeclOrder = i + 1
		Stakeholders.MustRegister(s.ID, s)
	}
}
