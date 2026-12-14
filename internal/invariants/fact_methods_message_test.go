package invariants

import (
	"errors"
	"strings"
	"testing"
)

// The message must say what is wrong and what to do, not claim that a method
// which IS zero-argument and single-result is not, and not end in "(resolver: <nil>)".
func TestAtomSubjectMessageSaysWhatToDo(t *testing.T) {
	plain := atomSubjectMessage("Shop.PayInPlace", nil)
	for _, want := range []string{"Shop.PayInPlace", "single `return <expression>`", "hotamspec.WithCase"} {
		if !strings.Contains(plain, want) {
			t.Errorf("message must mention %q: %s", want, plain)
		}
	}
	if strings.Contains(plain, "<nil>") {
		t.Errorf("message must not print a nil error: %s", plain)
	}
	withErr := atomSubjectMessage("Shop.Nope", errors.New("no such method"))
	if !strings.Contains(withErr, "no such method") {
		t.Errorf("a resolver error must still be reported: %s", withErr)
	}
}
