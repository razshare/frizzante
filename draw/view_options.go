package draw

type Options[T any] struct {
	Position         int
	Height           int
	List             []T
	RenderTopHint    func() string
	RenderItem       func(c, i int, it T) string
	RenderBottomHint func() string
}
