package send

import (
	"fmt"
	"net/http"
	"net/url"
)

// Cookie sends a cookies to the http.
func Cookie(w http.ResponseWriter, key string, val string) {
	h := w.Header()
	ev := fmt.Sprintf("%s=%s; Path=/; HttpOnly", url.QueryEscape(key), url.QueryEscape(val))
	h.Set("Set-Cookie", ev)
}
