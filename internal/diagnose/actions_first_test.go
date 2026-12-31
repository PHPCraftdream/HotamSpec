package diagnose

import "testing"

func TestActionsFirstStartsWithTheNextAction(t *testing.T) {
	t.Parallel()
	note, first, second := Signal{Check: featureBlockedCondition}, Signal{Check: "a"}, Signal{Check: "b"}
	for name, signals := range map[string][]Signal{
		"the note stands first": {note, first, second}, "in the middle": {first, note, second}, "nothing but the note": {note}, "nothing": nil,
	} {
		ordered := ActionsFirst(signals)
		if len(ordered) != len(signals) {
			t.Errorf("%s: %d of %d signals left", name, len(ordered), len(signals))
		}
		if next, ok := NextAction(signals); ok && ordered[0].Check != next.Check {
			t.Errorf("%s: starts with %s, the next action is %s", name, ordered[0].Check, next.Check)
		}
		if len(ordered) > 2 && (ordered[1].Check != "b" || ordered[2].Check != featureBlockedCondition) {
			t.Errorf("%s: order %v", name, ordered)
		}
	}
}
