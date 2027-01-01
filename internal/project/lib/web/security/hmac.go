package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
)

// HmacSha256 computes hmac hash using sha256 checksum.
func HmacSha256(txt string, key string) string {
	h := hmac.New(sha256.New, []byte(key))
	h.Write([]byte(txt))
	frm := h.Sum(nil)
	to := make([]byte, 64)
	var i int
	for _, b := range frm {
		to[i] = HexTable[b>>4]
		to[i+1] = HexTable[b&0x0f]
		i += 2
	}
	return string(to)
}

// HmacSha512 computes hmac hash using sha512 checksum.
func HmacSha512(txt string, key string) string {
	h := hmac.New(sha512.New, []byte(key))
	h.Write([]byte(txt))
	frm := h.Sum(nil)
	to := make([]byte, 128)
	var i int
	for _, b := range frm {
		to[i] = HexTable[b>>4]
		to[i+1] = HexTable[b&0x0f]
		i += 2
	}
	return string(to)
}

// HmacVerifySha256 verifies hmac hash using sha256 checksum.
func HmacVerifySha256(txt string, key string, sgn string) bool {
	xpc := HmacSha256(txt, key)
	return hmac.Equal([]byte(sgn), []byte(xpc))
}

// HmacVerifySha512 verifies hmac hash using sha512 checksum.
func HmacVerifySha512(txt string, key string, sgn string) bool {
	xpc := HmacSha512(txt, key)
	return hmac.Equal([]byte(sgn), []byte(xpc))
}
