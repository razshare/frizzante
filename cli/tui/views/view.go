package views

type View[T any] struct {
	PositionStart int
	PositionEnd   int
	ItemsAll      []T
	ItemsVisible  []T
	ItemsPrefix   []T
	ItemsSuffix   []T
}
