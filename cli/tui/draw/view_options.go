package draw

import "github.com/razshare/frizzante/v2/internal/project/lib/core/lists"

type Options[T any] struct {
	Title            string
	Position         int
	Height           int
	List             *lists.Async[T]
	RenderTopHint    func() string
	RenderItem       func(c, i int, it T) string
	RenderBottomHint func() string
}
