package stores

import "strings"

func Writable[T any](key ...string) (get func() T, set func(T)) {
	Writables.Mutex.Lock()
	defer Writables.Mutex.Unlock()
	keyJoined := strings.Join(key, "/")
	get = func() (value T) {
		if valueLocal, exists := Writables.Items[keyJoined]; !exists {
			Writables.Items[keyJoined] = value
		} else {
			value = valueLocal.(T)
		}
		return
	}
	set = func(value T) {
		Writables.Mutex.Lock()
		defer Writables.Mutex.Unlock()
		Writables.Items[keyJoined] = value
	}
	return
}
