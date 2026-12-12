package views

type ViewOptions[T any] struct {
	Items   []T
	Current int
	Height  int
}
