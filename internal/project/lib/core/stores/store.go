package stores

type Store[T any] struct {
	Get       func() T
	Set       func(val T)
	Acquire   func() (val T, set func(val T), rls func())
	Subscribe func(read func(val T)) (unsub func())
}
