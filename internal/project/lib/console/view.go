package console

type View[T any] struct {
	PositionCurrent int
	PositionStart   int
	PositionEnd     int
	ItemsAll        []T
	ItemsVisible    []T
	ItemsPrefix     []T
	ItemsSuffix     []T
}
