package send

import (
	"testing"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/mocks"
)

func TestJson(t *testing.T) {
	type Payload struct {
		Key string `json:"key"`
	}
	_, w := mocks.NewExchange()
	if err := Json(w, Payload{Key: "value"}); err != nil {
		t.Fatal("json encoding should succeed")
	}
	if string(w.MockBytes) != `{"key":"value"}` {
		t.Fatal("content should be json")
	}
}
