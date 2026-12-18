package stores

import "sync"

type Store[T any] struct {
	Id    string
	Value T
	Mutex sync.Mutex
}
