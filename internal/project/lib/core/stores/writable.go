package stores

import "strings"

func Writable[T any](key ...string) (get func() T, set func(T)) {
	Storage.Mutex.Lock()
	defer Storage.Mutex.Unlock()
	keyJoined := strings.Join(key, "/")
	get = func() (value T) {
		if valueLocal, exists := Storage.Items[keyJoined]; !exists {
			Storage.Items[keyJoined] = value
		} else {
			value = valueLocal.(T)
		}
		return
	}
	set = func(value T) {
		Storage.Mutex.Lock()
		defer Storage.Mutex.Unlock()
		Storage.Items[keyJoined] = value
	}
	return
}
