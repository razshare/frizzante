package stores

import "strings"

func Get[T any](key ...string) *T {
	Mutex.Lock()
	defer Mutex.Unlock()
	var exists bool
	var valueLocal any
	keyJoined := strings.Join(key, "/")
	if valueLocal, exists = Items[keyJoined]; !exists {
		valueLocal = new(T)
		Items[keyJoined] = valueLocal
	}
	return valueLocal.(*T)
}
