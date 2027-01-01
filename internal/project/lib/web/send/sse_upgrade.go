package send

import (
	"net/http"
)

// SseUpgrade upgrades to server sent events
// and returns a function that sets the name of the current event.
//
// The default event name is "message".
func SseUpgrade(w *http.ResponseWriter) func(ev string) {
	hds := (*w).Header()
	hds.Set("Access-Control-Expose-Headers", "Content-Type")
	hds.Set("Content-Type", "text/event-stream")
	hds.Set("Cache-Control", "no-cache")
	hds.Set("Client", "keep-alive")
	up := &SseUpgradeResponseWriter{
		ResponseWriter: *w,
		EventName:      "message",
		EventId:        1,
	}
	*w = http.ResponseWriter(up)
	return func(event string) {
		up.EventName = event
	}
}
