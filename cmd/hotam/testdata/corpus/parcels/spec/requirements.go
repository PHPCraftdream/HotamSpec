// Requirements of this domain, authored as code. The atoms come from the tests in
// model/; here each one is only linked to the points of the analyst's task it
// decomposes (manifest conformance.clauses, sources in sources/).
package spec

import hotamontology "parcels-spec/hotamontology"

var Requirements = hotamontology.New[hotamontology.Requirement]()

func decomposes(id string, clauses ...string) {
	links := make([]hotamontology.ClauseLink, 0, len(clauses))
	for _, clause := range clauses {
		links = append(links, hotamontology.ClauseLink{ClauseID: clause})
	}
	Requirements.MustRegister(id, hotamontology.Requirement{ID: id, ClauseLinks: links})
}

func init() {
	decomposes("R-parcel-free-delivery", "delivery-1", "delivery-3-never-free")
	decomposes("R-parcel-delivery-cents", "delivery-2", "delivery-3-adds-10")
	decomposes("R-parcel-too-heavy", "delivery-4")
}
