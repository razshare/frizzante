package views

type View[T any] struct {
	Items []T
	Start int
	End   int
}
