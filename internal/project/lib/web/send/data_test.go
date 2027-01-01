package send

import (
	"testing"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/mocks"
)

func TestData(t *testing.T) {
	_, writer := mocks.NewExchange()
	if err := Data(writer, []byte("hello world")); err != nil {
		t.Fatal("message should succeed")
	}
	if string(writer.MockBytes) != "hello world" {
		t.Fatal("content should be hello world")
	}
}
