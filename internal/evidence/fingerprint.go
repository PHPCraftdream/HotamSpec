package evidence

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/source"
)

// InputsFingerprint identifies what a report was collected from: the graph and
// manifest, the module inputs the execution cache keys on, and the declared
// sources. It does not depend on where the checkout lies.
func InputsFingerprint(g *ontology.Graph) (string, error) {
	inputs, err := gate.ExecutionInputsFingerprint(g)
	if err != nil {
		return "", err
	}
	digest := sha256.New()
	fmt.Fprintf(digest, "%s\n", inputs)
	for _, name := range []string{"graph.json", "manifest.json"} {
		data, err := os.ReadFile(filepath.Join(g.DomainDir, name))
		if err != nil && !os.IsNotExist(err) {
			return "", err
		}
		data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
		fmt.Fprintf(digest, "%s %x\n", name, sha256.Sum256(data))
	}
	for _, check := range source.Verify(g) {
		fmt.Fprintf(digest, "%q %q %s %s\n", check.SourceID, check.Anchor, check.Status, check.ActualSHA256)
	}
	return "v1:" + hex.EncodeToString(digest.Sum(nil)), nil
}
