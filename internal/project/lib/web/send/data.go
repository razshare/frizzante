package send

import "net/http"

// Data sends data.
//
// Compatible with websockets and server sent events.
func Data(w http.ResponseWriter, val []byte) (err error) {
	_, err = w.Write(val)
	return
}
