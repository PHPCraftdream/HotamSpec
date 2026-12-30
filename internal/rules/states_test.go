package rules

// The states several tests are about, one function each; every call builds the
// object anew (R-shared-test-state-has-one-factory).

// A settled requirement about the framework's own machinery.
func settledPlumbing() Placement { return Placement{Status: "SETTLED", Plumbing: true} }

// A gate postponed for a stated reason that names no conflict.
func reasonedPostponement() Postponement {
	return Postponement{State: "DEFERRED", Reason: "waits for the load test"}
}

// A gate signed with words and no name under them.
func wordsWithoutSigner() Passage { return Passage{State: "SIGNED", Words: "Approved."} }
