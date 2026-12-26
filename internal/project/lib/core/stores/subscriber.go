package stores

type Subscriber[T any] struct {
	Callback func(val T)
	Active   bool
}
