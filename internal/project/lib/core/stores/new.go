package stores

import (
	"sync"
)

func New[T any](val T) Store[T] {
	var loc = &val
	var mut sync.Mutex
	var subs []Subscriber[T]
	return Store[T]{
		Get: func() (out T) {
			mut.Lock()
			defer mut.Unlock()
			out = *loc
			return
		},
		Set: func(in T) {
			mut.Lock()
			*loc = in
			for _, sub := range subs {
				if sub.Active {
					continue
				}
				sub.Active = true
				mut.Unlock()
				sub.Callback(in)
				mut.Lock()
				sub.Active = false
			}
			mut.Unlock()
		},
		Acquire: func() (it *T, rls func()) {
			mut.Lock()
			it = loc
			rls = mut.Unlock
			return
		},
		Subscribe: func(cb func(val T)) (unsub func()) {
			mut.Lock()
			sub := Subscriber[T]{Callback: cb}
			subs = append(subs, sub)
			lloc := *loc
			mut.Unlock()
			sub.Active = true
			sub.Callback(lloc)
			sub.Active = false
			unsub = func() {
				var tmp []Subscriber[T]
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
