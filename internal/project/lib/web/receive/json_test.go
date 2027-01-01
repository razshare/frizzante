package receive

import (
	"testing"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/mocks"
)

func TestJson(t *testing.T) {
	type Payload struct {
		Key string `json:"key"`
	}
	r, _ := mocks.NewExchange()
	bo := r.Body.(*mocks.RequestBody)
	bo.MockBuffer = []byte(`{"key":"value"}`)
	var pay Payload
	if err := Json(r, &pay); err != nil {
		t.Fatal("json parsing should succeed")
	}
	if pay.Key != "value" {
		t.Fatal("key should be value")
	}
}
