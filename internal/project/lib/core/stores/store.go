package stores

import "sync"

type Store[T any] struct {
	Id          string
	Value       T
	Subscribers []func(value T)
	Mutex       sync.Mutex
}
