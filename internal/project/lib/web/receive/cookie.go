package receive

import (
	"net/http"
	"net/url"
)

// Cookie reads the contents of a cookie from the message and returns the value.
func Cookie(r *http.Request, key string) (val string, err error) {
	var cki *http.Cookie
	if cki, err = r.Cookie(key); err != nil {
		return
	}
	val, err = url.QueryUnescape(cki.Value)
	return
}
