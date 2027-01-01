package security

import "testing"

func TestRandomHex(t *testing.T) {
	hx1 := RandomHex(16)
	if len(hx1) != 32 {
		t.Fatal("random hex should be 32 characters for 16 bytes")
	}
	hx2 := RandomHex(16)
	if hx1 == hx2 {
		t.Fatal("two random hex values should not be equal")
	}
}
