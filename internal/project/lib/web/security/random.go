package security

import "crypto/rand"

func RandomHex(len int) string {
	buf := make([]byte, len)
	_, _ = rand.Read(buf)
	to := make([]byte, len*2)
	var i int
	for _, b := range buf {
		to[i] = HexTable[b>>4]
		to[i+1] = HexTable[b&0x0f]
		i += 2
	}
	return string(to)
}
