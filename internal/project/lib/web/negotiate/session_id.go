package negotiate

import (
	"errors"
	"net/http"
	"uuid"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/send"
)

// SessionId tries to find a session id among the request cookies.
//
// If no session id is found, it creates a new one, adds it to the response header, and returns it.
func SessionId(w http.ResponseWriter, r *http.Request) (val string, err error) {
	var cki *http.Cookie
	if cki, err = r.Cookie("session-id"); err != nil {
		if !errors.Is(err, http.ErrNoCookie) {
			return
		}
		err = nil
	} else {
		if val = cki.Value; val != "" {
			return
		}
	}
	val = uuid.New().String()
	r.AddCookie(&http.Cookie{Name: "session-id", Value: val})
	send.Cookie(w, "session-id", val)
	return
}
