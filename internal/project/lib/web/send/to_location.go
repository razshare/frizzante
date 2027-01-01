package send

import "net/http"

func ToLocation(w http.ResponseWriter, l string) {
	w.Header().Add("Location", l)
	w.WriteHeader(http.StatusSeeOther)
}
