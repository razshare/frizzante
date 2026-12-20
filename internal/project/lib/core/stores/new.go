package stores

import (
	"sync"
)

func New[T any](val T) Store[T] {
	var loc = &val
	var mut sync.Mutex
	var subs []func(val T)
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
			for _, sub := range subs {
				sub(in)
			}
		},
		Acquire: func() (it T, set func(val T), rls func()) {
			mut.Lock()
			it = *loc
			set = func(val T) { *loc = val }
			rls = mut.Unlock
			return
		},
		Subscribe: func(sub func(val T)) (unsub func()) {
			mut.Lock()
			defer mut.Unlock()
			subs = append(subs, sub)
			unsub = func() {
				var tmp []func(val T)
				for _, it := range subs {
					tmp = append(tmp, it)
				}
				mut.Lock()
				subs = tmp
				mut.Unlock()
			}
			return
		},
	}
}
