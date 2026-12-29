package proposal

import (
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/diagnose"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	hotamspec "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

// TestApply_ThenDiagnose_ClosesTriggeringAction enforces
// R-verify-closure-per-action COMPOSITIONALLY: a diagnosable condition flagged
// by diagnose.DiagnoseSignals (an ACKNOWLEDGED conflict stalled for a decision)
// is resolved by an applied ConflictTransition, and re-running the diagnosis
// confirms the triggering action is GONE. This proves the apply->re-diagnose
// loop actually closes the loop — not merely that apply does not crash.
//
// If apply ever landed a transition yet the same (Check, Target) action
// re-surfaced in the post-apply diagnosis, this test fails: the feedback edge
// that makes the active loop safe to automate (per the requirement's WHY) would
// be broken. The pre-apply Fatal guards against the fixture silently losing the
// triggering condition (which would make the post-apply assertion vacuous).
func TestApply_ThenDiagnose_ClosesTriggeringAction(t *testing.T) {
	t.Parallel()
	cid := ontology.ConflictIdentity("cost-vs-flexibility", "shared scenario")
	path := writeTempGraph(t, baseGraph())
	s := hotamspec.NewScenario(t, "R-verify-closure-per-action", "An action disappears from the list once a decision settles it")
	s.In("ru", "Действие исчезает из списка, когда решение его закрывает")
	s.Given("a graph with a conflict that is acknowledged and still waits for a decision")
	s.In("ru", "граф с конфликтом, который признан и всё ещё ждёт решения")

	// BEFORE: the stalled-conflict action is present in the diagnosis.
	before := diagnose.DiagnoseSignals(reload(t, path), today)
	if !hasAcknowledgedStalledSignal(before, cid) {
		t.Fatalf("pre-apply fixture broken: no conflict_acknowledged_stalled signal for %s among %d signals — the triggering condition this test resolves is absent",
			cid, len(before))
	}

	s.When("the next actions are asked for")
	s.In("ru", "спрашивают о следующих действиях")
	s.Then("the waiting conflict is among them", hasAcknowledgedStalledSignal(before, cid))
	s.In("ru", "среди них есть ждущий конфликт")

	// LAND: apply a DECIDED transition that resolves the stalled conflict.
	transition := ProposedConflictTransition{
		ConflictID:   cid,
		NewLifecycle: "DECIDED(chose option A for clarity)",
		DecidedBy:    "outsider",
	}
	if err := Apply(path, today, transition); err != nil {
		t.Fatalf("Apply DECIDED transition: %v", err)
	}

	// AFTER: re-run diagnosis; the triggering action is GONE.
	after := diagnose.DiagnoseSignals(reload(t, path), today)
	s.When("a decision signed by a person is applied and the actions are asked for again")
	s.In("ru", "применяют решение, подписанное человеком, и снова спрашивают о действиях")
	s.Then("the conflict is no longer among them", !hasAcknowledgedStalledSignal(after, cid))
	s.In("ru", "этого конфликта среди них больше нет")
	if hasAcknowledgedStalledSignal(after, cid) {
		t.Errorf("post-apply: conflict_acknowledged_stalled for %s still present after a DECIDED transition — apply->re-diagnose did not close the triggering action",
			cid)
	}
}

// hasAcknowledgedStalledSignal reports whether signals contains the
// conflict_acknowledged_stalled action (Check+Target) for conflictID. It keys on
// the exact (Check, Target) pair the diagnosis emits for an ACKNOWLEDGED
// conflict, so other unrelated signals never mask the result.
func hasAcknowledgedStalledSignal(signals []diagnose.Signal, conflictID string) bool {
	for _, s := range signals {
		if s.Check == "conflict_acknowledged_stalled" && s.Target == conflictID {
			return true
		}
	}
	return false
}

func TestWhatNow_AnswersWithOrWithoutWork(t *testing.T) {
	t.Parallel()
	s := hotamspec.NewScenario(t, "R-agent-never-lost", "The question what to do now always has an answer")
	s.In("ru", "На вопрос «что делать дальше» всегда есть ответ")
	s.When("it is asked of a domain with nothing in it")
	s.In("ru", "его задают домену, в котором ничего нет")
	s.Eq("the answer is", diagnose.TopAction(&ontology.Graph{}, today), "none — graph clean")
	s.In("ru", "ответ")

	answer := diagnose.TopAction(reload(t, writeTempGraph(t, baseGraph())), today)
	if answer == "" {
		t.Fatal("what-now gave no answer")
	}
	s.When("it is asked of a domain with a conflict that waits for a decision")
	s.In("ru", "его задают домену, где конфликт ждёт решения")
	s.Then("the answer names an action", answer != "" && answer != "none — graph clean")
	s.In("ru", "ответ называет действие")
}
