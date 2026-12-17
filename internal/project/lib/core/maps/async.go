package maps

import "sync"

type Async[K string | int, T any] struct {
	Mutex sync.Mutex
	Items map[K]T
}
