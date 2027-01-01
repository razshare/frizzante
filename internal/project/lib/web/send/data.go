package send

import "net/http"

// Data sends data.
//
// Compatible with websockets and server sent events.
func Data(writer http.ResponseWriter, value []byte) (err error) {
	_, err = writer.Write(value)
	return
}
