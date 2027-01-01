package loader

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
)

// lockData is the on-disk shape of graph.lock. SHA256/UpdatedAt/Note are the
// original graph.json content pin (R-no-hand-edit-graph). DisciplineFullObserved
// is the F2 discipline ratchet (task W7.2, @fx finding F2): once a domain's
// manifest.json has EVER been observed with discipline:"full", this field is
// pinned true and NEVER goes back to false -- a resolver who silently removes
// or downgrades the discipline key from manifest.json cannot un-pin it, so
// check_discipline_ratchet (internal/invariants) fires on the regression. This
// field is ADDITIVE (json:"discipline_full_observed,omitempty"): an existing
// graph.lock written before F2 lacks the field entirely and decodes with the
// Go zero value (false), preserving 100% backward compatibility with every
// graph.lock already on disk -- the same additive-field convention
// Requirement.blocked_on/implemented_by/verified_by already established for
// graph.json's own schema migrations.
//
// ClaimAuthorityScenarioObserved is the F2-shaped ratchet pin for
// claim_authority:"scenario" (task #388/W0.1), symmetric with
// DisciplineFullObserved above: once a domain's manifest.json has EVER been
// observed with claim_authority:"scenario", this field is pinned true and
// NEVER goes back to false, closing the identical silent-regression gap F2
// closed for discipline:"full" (see check_claim_authority_ratchet,
// internal/invariants/claim_authority_ratchet.go). ADDITIVE
// (json:"claim_authority_scenario_observed,omitempty"): an existing
// graph.lock written before this field existed lacks it entirely and decodes
// with the Go zero value (false) -- 100% backward compatible with every
// graph.lock already on disk, the same convention DisciplineFullObserved
// itself established.
// PublicSurfaceAuthorityLinkedObserved is the F2-shaped ratchet pin for
// public_surface_authority:"linked" (task #396/W1.4), symmetric with
// ClaimAuthorityScenarioObserved above: once a domain's manifest.json has
// EVER been observed with public_surface_authority:"linked", this field is
// pinned true and NEVER goes back to false, closing the identical
// silent-regression gap F2 closed for discipline:"full" (see
// check_public_surface_authority_ratchet, internal/invariants/
// public_surface_authority_ratchet.go). ADDITIVE
// (json:"public_surface_authority_linked_observed,omitempty"): an existing
// graph.lock written before this field existed lacks it entirely and decodes
// with the Go zero value (false) -- 100% backward compatible with every
// graph.lock already on disk, the same convention DisciplineFullObserved/
// ClaimAuthorityScenarioObserved themselves established.
//
// ScenarioAuthorityQualityObserved is the F2-shaped ratchet pin for
// scenario_authority:"quality" (task #397/W1.5), symmetric with
// PublicSurfaceAuthorityLinkedObserved above: once a domain's manifest.json
// has EVER been observed with scenario_authority:"quality", this field is
// pinned true and NEVER goes back to false, closing the identical
// silent-regression gap F2 closed for discipline:"full" (see
// check_scenario_authority_ratchet, internal/invariants/
// scenario_authority_ratchet.go). ADDITIVE
// (json:"scenario_authority_quality_observed,omitempty"): an existing
// graph.lock written before this field existed lacks it entirely and decodes
// with the Go zero value (false) -- 100% backward compatible with every
// graph.lock already on disk, the same convention DisciplineFullObserved/
// ClaimAuthorityScenarioObserved/PublicSurfaceAuthorityLinkedObserved
// themselves established.
type lockData struct {
	SHA256                               string `json:"sha256"`
	UpdatedAt                            string `json:"updated_at"`
	Note                                 string `json:"note"`
	DisciplineFullObserved               bool   `json:"discipline_full_observed,omitempty"`
	ClaimAuthorityScenarioObserved       bool   `json:"claim_authority_scenario_observed,omitempty"`
	PublicSurfaceAuthorityLinkedObserved bool   `json:"public_surface_authority_linked_observed,omitempty"`
	ScenarioAuthorityQualityObserved     bool   `json:"scenario_authority_quality_observed,omitempty"`
	// AtomShapeStrictObserved pins atom_shape:"strict" one-way, like the pins
	// above (check_atom_shape_ratchet).
	AtomShapeStrictObserved bool `json:"atom_shape_strict_observed,omitempty"`

	raw []byte // the file it was read from
}

func LockPath(graphPath string) string {
	return filepath.Join(filepath.Dir(graphPath), "graph.lock")
}

// sha256File hashes the file as text, so a checkout's line endings do not count.
func sha256File(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return fsio.TextSHA256(data), nil
}

// WriteLock writes (or refreshes) graph.lock next to graphPath. It computes
// the sha256 of graph.json and writes it together with a timestamp and note.
//
// F2 DISCIPLINE RATCHET (task W7.2, @fx finding F2): WriteLock ALSO reads the
// manifest.json sitting next to graph.json (once, for every door in oneWayDoors) and, if the
// live discipline is "full", pins DisciplineFullObserved=true in the lock. The
// ratchet is ONE-WAY: if the EXISTING lock already has DisciplineFullObserved=
// true, it stays true even if the live manifest's discipline is no longer "full"
// (the resolver removed or downgraded the key) -- exactly the one-way-door
// semantics the scenario-spec design specifies for discipline:full.
// This means a domain that was EVER discipline:full and then silently regressed
// will have lock.DisciplineFullObserved=true but live discipline!="" --
// check_discipline_ratchet (internal/invariants) detects that mismatch and
// fires a violation. A domain that has NEVER been discipline:full leaves
// DisciplineFullObserved at false (or absent in older locks), and the ratchet
// is a no-op for it.
func WriteLock(graphPath string, note string) error {
	graph, err := os.ReadFile(graphPath)
	if err != nil {
		return fmt.Errorf("write lock: hash %s: %w", graphPath, err)
	}
	pins, err := readLockData(graphPath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("write lock: the pins of %s cannot be read: %w", LockPath(graphPath), err)
	}
	manifest, err := manifestDigest(ManifestPath(graphPath))
	if err != nil {
		return fmt.Errorf("write lock: %w", err)
	}
	_, err = writeLock(graphPath, note, graph, pins, manifest)
	return err
}

// writeLock pins graph, the bytes that were checked, and fails if graphPath holds
// others by now, the lock is no longer the one pins (nil: none) were read from, or
// manifest is not the digest of manifest.json. It returns the lock it wrote.
// Pins carry over from the previous lock: once true, always true.
func writeLock(graphPath, note string, graph []byte, pins *lockData, manifest string) ([]byte, error) {
	var lock lockData
	if pins != nil {
		lock = *pins
		// A write with nothing to say (a history append completing the write
		// before it) keeps that write's note.
		if note == "" {
			note = pins.Note
		}
	}
	lock.SHA256, lock.UpdatedAt, lock.Note = fsio.TextSHA256(graph), time.Now().UTC().Format(time.RFC3339), note
	live, read, err := readManifest(ManifestPath(graphPath))
	if err != nil {
		return nil, fmt.Errorf("write lock: which one-way doors are open: %w", err)
	}
	if read != manifest {
		return nil, errManifestChanged(graphPath)
	}
	for _, d := range oneWayDoors {
		if live != nil && d.open(live) {
			*d.pin(&lock) = true
		}
	}
	data, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("write lock: marshal: %w", err)
	}
	data = append(data, '\n')
	unchanged := func() error {
		if now, err := os.ReadFile(graphPath); err != nil || !bytes.Equal(now, graph) {
			return fmt.Errorf("%w: graph.json is not the one being pinned", ErrGraphChanged)
		}
		now, err := os.ReadFile(LockPath(graphPath))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if (err == nil) != (pins != nil) || pins != nil && !bytes.Equal(now, pins.raw) {
			return fmt.Errorf("%w: someone else changed graph.lock meanwhile", ErrGraphLockMismatch)
		}
		return checkManifest(graphPath, manifest)
	}
	if err := atomicWriteFile(LockPath(graphPath), data, unchanged); err != nil {
		return nil, fmt.Errorf("write lock: %s: %w", LockPath(graphPath), err)
	}
	return data, nil
}

// checkManifest fails when manifest.json is not the one with this digest.
func checkManifest(graphPath, digest string) error {
	now, err := manifestDigest(ManifestPath(graphPath))
	if err != nil {
		return err
	}
	if now != digest {
		return errManifestChanged(graphPath)
	}
	return nil
}

func errManifestChanged(graphPath string) error {
	return fmt.Errorf("%w: %s holds other options than the change was judged by; nothing was written, run the command again", ErrManifestChanged, ManifestPath(graphPath))
}

// readLockData reads and parses the graph.lock sitting next to graphPath.
// Returns an error if the lock does not exist or cannot be parsed -- callers
// that want to treat absence as "no pin yet" should check the error and fall
// back to the zero value (DisciplineFullObserved=false), which WriteLock's
// own ratchet logic already does.
func readLockData(graphPath string) (*lockData, error) {
	lockPath := LockPath(graphPath)
	raw, err := os.ReadFile(lockPath)
	if err != nil {
		return nil, err
	}
	return parseLock(raw)
}

func parseLock(raw []byte) (*lockData, error) {
	var lock lockData
	if err := json.Unmarshal(raw, &lock); err != nil {
		return nil, err
	}
	// A pin given twice would read as the last one: true, then false is no pin.
	if err := CheckRepeatedKeys(raw, lock); err != nil {
		return nil, err
	}
	lock.raw = raw
	return &lock, nil
}

// readPin reports whether door d was ever observed for the domain of
// graphPath; (false, false) when graph.lock is absent or unreadable.
func readPin(graphPath string, d oneWayDoor) (observed bool, exists bool) {
	lock, err := readLockData(graphPath)
	if err != nil {
		return false, false
	}
	return *d.pin(lock), true
}

// ReadDisciplinePin reads the discipline:"full" pin.
func ReadDisciplinePin(graphPath string) (observed bool, exists bool) {
	return readPin(graphPath, disciplineDoor)
}

// ReadClaimAuthorityPin reads the claim_authority:"scenario" pin.
func ReadClaimAuthorityPin(graphPath string) (observed bool, exists bool) {
	return readPin(graphPath, claimAuthorityDoor)
}

// ReadPublicSurfaceAuthorityPin reads the public_surface_authority:"linked" pin.
func ReadPublicSurfaceAuthorityPin(graphPath string) (observed bool, exists bool) {
	return readPin(graphPath, publicSurfaceAuthorityDoor)
}

// ReadScenarioAuthorityPin reads the scenario_authority:"quality" pin.
func ReadScenarioAuthorityPin(graphPath string) (observed bool, exists bool) {
	return readPin(graphPath, scenarioAuthorityDoor)
}

// ReadAtomShapePin reads the atom_shape:"strict" pin.
func ReadAtomShapePin(graphPath string) (observed bool, exists bool) {
	return readPin(graphPath, atomShapeDoor)
}

func VerifyLock(graphPath string) (bool, error) {
	lockPath := LockPath(graphPath)
	raw, err := os.ReadFile(lockPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, fmt.Errorf("verify lock: %s absent (run WriteGraph or WriteLock to create it)", lockPath)
		}
		return false, fmt.Errorf("verify lock: read %s: %w", lockPath, err)
	}
	lock, err := parseLock(raw)
	if err != nil {
		return false, fmt.Errorf("verify lock: parse %s: %w", lockPath, err)
	}
	if lock.SHA256 == "" {
		return false, fmt.Errorf("verify lock: %s: empty sha256", lockPath)
	}
	graph, err := os.ReadFile(graphPath)
	if err != nil {
		return false, fmt.Errorf("verify lock: hash %s: %w", graphPath, err)
	}
	_, ok := fsio.MatchSHA256(graph, lock.SHA256)
	return ok, nil
}
