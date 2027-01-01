package send

import "net/http"

// Message sends a message.
//
// Compatible with websockets and server sent events.
func Message(w http.ResponseWriter, val string) (err error) {
	_, err = w.Write([]byte(val))
	return
}
