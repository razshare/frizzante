package windows

type Window[T any] struct {
	Items []T
	Start int
	End   int
}
