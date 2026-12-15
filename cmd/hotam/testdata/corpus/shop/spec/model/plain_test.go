package model

import "testing"

func TestPlainSanity(t *testing.T) {
	if Created == Paid {
		t.Fatal("states must differ")
	}
}
