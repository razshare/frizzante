package send

import (
	"testing"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/mocks"
)

func TestMessage(t *testing.T) {
	_, writer := mocks.NewExchange()
	if err := Message(writer, "hello world"); err != nil {
		t.Fatal("message should succeed")
	}
	if string(writer.MockBytes) != "hello world" {
		t.Fatal("content should be hello world")
	}
}
