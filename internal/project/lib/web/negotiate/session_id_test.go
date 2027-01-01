package negotiate

import (
	"testing"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/mocks"
)

func TestSessionId(t *testing.T) {
	r, w := mocks.NewExchange()
	r.Header.Set("Cookie", "session-id=value;")
	if val, err := SessionId(w, r); err != nil || val != "value" {
		t.Fatal("session id should be value")
	}
}
