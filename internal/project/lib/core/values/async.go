package values

import "sync"

func Async[T any](val T) (get func() T, set func(val T)) {
	var mut sync.Mutex
	get = func() (out T) {
		mut.Lock()
		defer mut.Unlock()
		out = val
		return
	}
	set = func(in T) {
		mut.Lock()
		defer mut.Unlock()
		val = in
	}
	return
}
