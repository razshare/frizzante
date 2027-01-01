package receive

import (
	"testing"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/mocks"
)

func TestCookie(t *testing.T) {
	r, _ := mocks.NewExchange()
	r.Header.Set("Cookie", "cookie=monster;")

	if cki, err := Cookie(r, "cookie"); err != nil || cki != "monster" {
		t.Fatal("cookie should be monster")
	}
}

func TestCookieEmptyKey(t *testing.T) {
	r, _ := mocks.NewExchange()
	if cki, err := Cookie(r, ""); err == nil || cki != "" {
		t.Fatal("cookie should be empty")
	}
}

func TestCookieInvalidContent(t *testing.T) {
	r, _ := mocks.NewExchange()
	r.Header.Set("Cookie", "cookie=%monster;")
	if cki, err := Cookie(r, "cookie"); err == nil || cki != "" {
		t.Fatal("cookie should be empty")
	}
}
