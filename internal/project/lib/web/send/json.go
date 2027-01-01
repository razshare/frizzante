package send

import (
	"encoding/json"
	"net/http"
)

// Json sends json content.
//
// Compatible with websockets and server sent events.
func Json(w http.ResponseWriter, val any) (err error) {
	var d []byte
	if d, err = json.Marshal(val); err != nil {
		return
	}
	_, err = w.Write(d)
	return
}
