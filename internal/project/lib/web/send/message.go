package send

import "net/http"

// Message sends a message.
//
// Compatible with websockets and server sent events.
func Message(writer http.ResponseWriter, value string) (err error) {
	_, err = writer.Write([]byte(value))
	return
}
