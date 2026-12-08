package views

type AlignOptions[T any] struct {
	Items   []T
	Current int
	Height  int
}
