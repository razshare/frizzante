package stores

import "sync"

func Async[T any](val T) Store[T] {
	var mut sync.Mutex
	return Store[T]{
		Get: func() (out T) {
			mut.Lock()
			defer mut.Unlock()
			out = val
			return
		},
		Set: func(in T) {
			mut.Lock()
			defer mut.Unlock()
			val = in
		},
	}
}
