package draw

import (
	"github.com/razshare/frizzante/v2/cli/tui/windows"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
)

type Options[T any] struct {
	Position         int
	Height           int
	List             stores.Store[[]T]
	RenderTopHint    func() string
	RenderItem       func(c, i int, it T) string
	RenderBottomHint func() string
	Previous         stores.Store[windows.Window[T]]
}
