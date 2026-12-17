package maps

func NewAsync[K string | int, T any]() *Async[K, T] {
	return &Async[K, T]{
		Items: make(map[K]T),
	}
}
