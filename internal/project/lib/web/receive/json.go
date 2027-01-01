package receive

import (
	"encoding/json"
	"io"
	"net/http"
)

// Json reads the next JSON-encoded message from the
// client and stores it in the value pointed to by value.
//
// Compatible with websockets and server sent events.
func Json(r *http.Request, val any) (err error) {
	var d []byte
	if d, err = io.ReadAll(r.Body); err != nil {
		return
	}
	if err = json.Unmarshal(d, &val); err != nil {
		return
	}
	return
}
