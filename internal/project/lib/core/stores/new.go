package stores

import "sync"

func New[T any](val T) Store[T] {
	var loc = &val
	var mut sync.Mutex
	return Store[T]{
		Get: func() (out T) {
			mut.Lock()
			defer mut.Unlock()
			out = *loc
			return
		},
		Set: func(in T) {
			mut.Lock()
			defer mut.Unlock()
			*loc = in
		},
		Acquire: func() (it T, set func(val T), rls func()) {
			mut.Lock()
			it = *loc
			set = func(val T) { *loc = val }
			rls = mut.Unlock
			return
		},
	}
}
