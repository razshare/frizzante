package lists

import "sync"

type Async[T any] struct {
	Mutex sync.Mutex
	Items []T
}
