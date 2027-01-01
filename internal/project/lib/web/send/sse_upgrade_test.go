package send

import (
	"net/http"
	"testing"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/mocks"
)

func TestSseUpgrade(t *testing.T) {
	_, w := mocks.NewExchange()
	cnv := http.ResponseWriter(w)
	SseUpgrade(&cnv)
	hdr := cnv.Header()
	if hdr.Get("Content-Type") != "text/event-stream" {
		t.Fatal("content type should be text/event-stream")
	}
}
