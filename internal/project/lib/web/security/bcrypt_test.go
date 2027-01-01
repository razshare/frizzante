package security

import "testing"

func TestBcryptHash(t *testing.T) {
	pw := "hello"
	sh, err := BcryptHash(pw)
	if err != nil {
		t.Fatal("error generating bcrypt hash:", err)
	}
	if !BcryptVerify(sh, pw) {
		t.Fatal("bcrypt compare should return true for correct password")
	}
	if BcryptVerify(sh, "wrong") {
		t.Fatal("bcrypt compare should return false for wrong password")
	}
}

func TestBcryptHashWithCost(t *testing.T) {
	pw := "hello"
	sh, err := BcryptHashWithCost(pw, 4)
	if err != nil {
		t.Fatal("error generating bcrypt hash with custom cost:", err)
	}
	if !BcryptVerify(sh, pw) {
		t.Fatal("bcrypt compare should return true for correct password with custom cost")
	}
}
