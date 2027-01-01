package send

import (
	"testing"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/mocks"
)

func TestMessage(t *testing.T) {
	_, w := mocks.NewExchange()
	if err := Message(w, "hello world"); err != nil {
		t.Fatal("message should succeed")
	}
	if string(w.MockBytes) != "hello world" {
		t.Fatal("content should be hello world")
	}
}
