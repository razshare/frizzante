package stores

type Store[T any] struct {
	Get func() T
	Set func(val T)
}
