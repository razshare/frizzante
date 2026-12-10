package console

type ViewAlignOptions[T any] struct {
	Items   []T
	Current int
	Height  int
}
