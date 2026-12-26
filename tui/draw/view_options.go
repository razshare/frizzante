package draw

import (
	"github.com/razshare/frizzante/v2/stores"
	"github.com/razshare/frizzante/v2/tui/windows"
)

type Options[T any] struct {
	Position         int
	Height           int
	List             []T
	RenderTopHint    func() string
	RenderItem       func(c, i int, it T) string
	RenderBottomHint func() string
	Previous         stores.Store[windows.Window[T]]
}
