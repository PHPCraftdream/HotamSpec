package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/registry"
	"github.com/PHPCraftdream/HotamSpec/internal/selfspec"
)

// The --confirm-hash handshake is the owner's signature on what the dry run
// showed. Changing the claim of a requirement that is only being ADDED must
// change that hash, or unread content lands under an old approval.
func TestSyncDiffHashCoversTheContentOfAddedRequirements(t *testing.T) {
	graphPath := filepath.Join(t.TempDir(), "graph.json")
	if err := os.WriteFile(graphPath, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	hashFor := func(claim string) string {
		t.Helper()
		reg := registry.New[ontology.Requirement]()
		reg.MustRegister("R-new-rule", ontology.Requirement{ID: "R-new-rule", Claim: claim, Owner: "owner", Status: "SETTLED", Why: "because", CreatedAt: "2026-12-14"})
		report, err := selfspec.SyncGraph(&ontology.Graph{}, reg, "2026-12-14")
		if err != nil {
			t.Fatal(err)
		}
		hash, err := computeSyncDiffHash(graphPath, report)
		if err != nil {
			t.Fatal(err)
		}
		domainHash, err := computeDomainSyncDiffHash(graphPath, report, nil)
		if err != nil {
			t.Fatal(err)
		}
		if hash == "" || domainHash == "" {
			t.Fatal("empty hash")
		}
		return hash + "/" + domainHash
	}
	if hashFor("Orders ship only after payment") == hashFor("Orders ship before payment") {
		t.Fatal("the diff-hash did not change when the claim of an ADDED requirement changed")
	}
	if hashFor("same claim") != hashFor("same claim") {
		t.Fatal("the diff-hash must be deterministic for identical content")
	}
}
