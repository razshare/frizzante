package views

type ViewOptions[T any] struct {
	Previous View[T]
	Position int
	Height   int
}
