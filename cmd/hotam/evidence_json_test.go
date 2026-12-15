package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/evidence"
)

func TestRemoveGeneratedEvidenceJSONPreservesAuthoredAndUnknownFiles(t *testing.T) {
	for _, data := range []string{
		`{"notes":"authored"}`,
		`{"schema_version":99,"conformance":{},"notes":"unknown schema"}`,
		`{"schema_version":2,"conformance":null,"notes":"not a report"}`,
		`{"schema_version":2,"conformance":{}} {"notes":"second document"}`,
	} {
		t.Run(data, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "evidence.json")
			if err := os.WriteFile(path, []byte(data), 0644); err != nil {
				t.Fatal(err)
			}
			if err := removeGeneratedEvidenceJSON(dir); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(path)
			if err != nil || string(got) != data {
				t.Fatalf("non-owned packet was removed or changed: data=%q err=%v", got, err)
			}
		})
	}
}

func TestRemoveGeneratedEvidenceJSONRemovesOwnedLegacyPacket(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "evidence.json")
	if err := os.WriteFile(path, []byte(`{"schema_version":2,"requirements":[],"findings":[],"sources":[],"conformance":{}}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := removeGeneratedEvidenceJSON(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("legacy automatic packet remains: %v", err)
	}
}

// The contract (AUTHORED-SPEC-CONTRACT §12): `--json --write` saves an opt-in
// packet and default publication removes ONLY recognized legacy automatic
// packets. An explicitly written packet has the same schema as a legacy dump,
// so it must carry its own origin marker, and removal must honour it.
func TestRemoveGeneratedEvidenceJSONKeepsExplicitPacket(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "evidence.json")
	explicit, err := encodeEvidenceReport(evidence.Report{SchemaVersion: 2})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, explicit, 0644); err != nil {
		t.Fatal(err)
	}
	if err := removeGeneratedEvidenceJSON(dir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(explicit) {
		t.Fatalf("an explicitly written packet was removed or changed: err=%v", err)
	}
}

func TestEncodeEvidenceReportMarksPacketAsExplicit(t *testing.T) {
	packet, err := encodeEvidenceReport(evidence.Report{SchemaVersion: 2})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(packet), `"packet": "explicit"`) {
		t.Fatalf("an explicit --json packet must carry its origin marker:\n%s", packet)
	}
}

// End to end through the real default publication: gen-spec keeps a packet
// written by `evidence --json --write` and still removes a legacy automatic
// dump of the same schema. Not parallel: genSpec prints to process stdout.
func TestGenSpecKeepsExplicitEvidencePacketAndRemovesLegacyOne(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the full gen-spec pipeline on a copied domain; skipped in -short")
	}
	t.Parallel()
	for _, tc := range []struct {
		name     string
		packet   func(t *testing.T) []byte
		wantKept bool
	}{
		{"explicit packet", func(t *testing.T) []byte {
			b, err := encodeEvidenceReport(evidence.Report{SchemaVersion: 2})
			if err != nil {
				t.Fatal(err)
			}
			return b
		}, true},
		{"legacy automatic dump", func(*testing.T) []byte {
			return []byte(`{"schema_version":2,"requirements":[],"findings":[],"sources":[],"conformance":{}}`)
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			domainDir := copySelfDomain(t)
			path := filepath.Join(domainDir, "docs", "gen", "evidence.json")
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, tc.packet(t), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := genSpecCommand([]string{"--domain", domainDir}, io.Discard); err != nil {
				t.Fatalf("gen-spec: %v", err)
			}
			_, err := os.Stat(path)
			if kept := err == nil; kept != tc.wantKept {
				t.Fatalf("evidence.json kept=%v, want %v (stat err: %v)", kept, tc.wantKept, err)
			}
		})
	}
}
