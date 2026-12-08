package views

type View[T any] struct {
	Items   []T
	Visible []T
	Current int
	Height  int
	Start   int
	End     int
}
