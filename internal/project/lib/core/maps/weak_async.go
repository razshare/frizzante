package maps

import (
	"sync"
	"weak"
)

type WeakAsync[K any, T any] struct {
	Mutex sync.Mutex
	Items map[weak.Pointer[K]]T
}
