package security

import "testing"

func TestSha1(t *testing.T) {
	sh := Sha1("hello")
	if sh != "aaf4c61ddcc5e8a2dabede0f3b482cd9aea9434d" {
		t.Fatal("hash should be aaf4c61ddcc5e8a2dabede0f3b482cd9aea9434d")
	}
}
