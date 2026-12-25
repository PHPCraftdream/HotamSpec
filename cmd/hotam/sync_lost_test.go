package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/registry"
)

func atomFixture(typ, method, claim string) ontology.Requirement {
	id := "R-" + strings.ToLower(typ+"-"+method)
	return ontology.Requirement{
		ID: id, Claim: claim, Owner: "owner", Status: ontology.StatusSETTLED,
		ImplementedBy: []string{"spec/model/" + strings.ToLower(typ) + ".go:" + typ + "." + method},
		VerifiedBy:    []string{"spec/model/" + strings.ToLower(typ) + "_test.go:Test" + method},
	}
}

func registryOf(reqs ...ontology.Requirement) *registry.Registry[ontology.Requirement] {
	reg := registry.New[ontology.Requirement]()
	for _, r := range reqs {
		reg.MustRegister(r.ID, r)
	}
	return reg
}

func TestRenamedTypeIsReportedWhole(t *testing.T) {
	t.Parallel()
	var before, after []ontology.Requirement
	for i := range 20 {
		method, claim := fmt.Sprintf("Rule%d", i), fmt.Sprintf("Rule number %d.", i)
		before = append(before, atomFixture("Order", method, claim))
		after = append(after, atomFixture("Purchase", method, claim))
	}
	err := refuseLostAtoms(before, registryOf(after...), "hotamontology")
	if err == nil {
		t.Fatal("twenty lost requirements were accepted")
	}
	for i := range 20 {
		for _, want := range []string{
			fmt.Sprintf("R-order-rule%d — probably R-purchase-rule%d now", i, i),
			fmt.Sprintf(`{ID: "R-order-rule%d", ImplementedBy: []string{"spec/model/purchase.go:Purchase.Rule%d"}}`, i, i),
			fmt.Sprintf(`{Kind: "replaces", Target: "R-order-rule%d"}`, i),
		} {
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("missing %q in:\n%v", want, err)
			}
		}
	}
}

func TestSuccessorIsNotGuessed(t *testing.T) {
	t.Parallel()
	old := atomFixture("Order", "Total", "Total — 5.")
	rejected := atomFixture("Order", "Gone", "Gone.")
	rejected.Status = ontology.StatusREJECTED
	unrelated := atomFixture("Basket", "Size", "Size — 2.")
	twinA, twinB := atomFixture("Cart", "Total", "Total — 5."), atomFixture("Bill", "Total", "Total — 5.")

	for name, tc := range map[string]struct {
		before []ontology.Requirement
		after  []ontology.Requirement
	}{
		"nothing alike":              {[]ontology.Requirement{old, rejected}, []ontology.Requirement{unrelated}},
		"two atoms alike":            {[]ontology.Requirement{old}, []ontology.Requirement{twinA, twinB}},
		"one atom for two old rules": {[]ontology.Requirement{twinA, twinB}, []ontology.Requirement{old}},
	} {
		lost := lostAtoms(tc.before, registryOf(tc.after...))
		if len(lost) == 0 {
			t.Errorf("%s: nothing reported", name)
		}
		for _, l := range lost {
			if l.req.ID == rejected.ID {
				t.Errorf("%s: a REJECTED requirement was reported", name)
			}
			if l.successor != nil {
				t.Errorf("%s: guessed %s for %s", name, l.successor.ID, l.req.ID)
			}
		}
	}
	if err := refuseLostAtoms([]ontology.Requirement{old}, registryOf(old), "ontology"); err != nil {
		t.Errorf("nothing is lost, got %v", err)
	}
}

// The printed entries work as they are: rename a type, paste them, sync once.
func TestExternal_RenamedTypeKeepsItsRequirements(t *testing.T) {
	if testing.Short() {
		t.Skip("external e2e: builds a real binary + spawns child processes; skipped in -short")
	}
	t.Parallel()
	bin, dir := buildSharedHotamBinary(t), t.TempDir()
	env := filteredEnv(t, "HOTAM_SPEC_PROJECT_ROOT", "HOTAM_SPEC_DOMAINS_ROOT")
	run := func(cwd string, args ...string) (string, error) {
		cmd := exec.Command(bin, args...)
		cmd.Dir, cmd.Env = cwd, env
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	project := filepath.Join(dir, "shop")
	if out, err := run(dir, "init-project", project, "--today", "2026-12-25"); err != nil {
		t.Fatalf("init-project: %v\n%s", err, out)
	}
	spec := filepath.Join(project, "domains", "main", "spec")
	write := func(name, body string) {
		t.Helper()
		path := filepath.Join(spec, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	author := func(typ string) {
		write("model/order.go", strings.ReplaceAll(`package model

type Order struct{ Price, Count int }

func Sample() Order { return Order{Price: 3, Count: 2} }

// Price of one item
func (o Order) ItemPrice() int { return o.Price }

// Total to pay
func (o Order) Total() int { return o.Price * o.Count }
`, "Order", typ))
		write("model/order_test.go", `package model

import (
	"testing"

	"main-spec/hotamspec"
)

func TestItemPrice(t *testing.T) { hotamspec.Fact(t, Sample().ItemPrice, 3) }

func TestTotal(t *testing.T) { hotamspec.Fact(t, Sample().Total, 6) }
`)
	}
	sync := func() string {
		t.Helper()
		out, err := run(project, "sync-domain", "--domain", "domains/main", "--today", "2026-12-25")
		if err != nil {
			t.Fatalf("dry run: %v\n%s", err, out)
		}
		_, hash, _ := strings.Cut(out, "diff-hash: ")
		landed, err := run(project, "sync-domain", "--domain", "domains/main", "--today", "2026-12-25", "--confirm-hash", strings.TrimSpace(hash))
		if err != nil {
			t.Fatalf("sync: %v\n%s", err, landed)
		}
		return landed
	}
	author("Order")
	sync()

	author("Purchase")
	out, err := run(project, "sync-domain", "--domain", "domains/main", "--today", "2026-12-25")
	if err == nil {
		t.Fatalf("the rename was accepted silently:\n%s", out)
	}
	keep, _, _ := strings.Cut(out, "The rule is gone or became another one")
	var entries []string
	for _, line := range strings.Split(keep, "\n") {
		if strings.HasPrefix(line, "\tRequirements.MustRegister(") {
			entries = append(entries, line)
		}
	}
	if len(entries) != 2 {
		t.Fatalf("want an entry for each of the two requirements, got %d:\n%s", len(entries), out)
	}
	write("requirements.go", "package spec\n\nimport hotamontology \"main-spec/hotamontology\"\n\n"+
		"var Requirements = hotamontology.New[hotamontology.Requirement]()\n\nfunc init() {\n"+strings.Join(entries, "\n")+"\n}\n")
	if landed := sync(); !strings.Contains(landed, "2 changed, 0 added") {
		t.Errorf("the two requirements should change in place:\n%s", landed)
	}
	if out, err := run(project, "all-violations", "--domain", "domains/main"); err != nil {
		t.Errorf("all-violations: %v\n%s", err, out)
	}
}
