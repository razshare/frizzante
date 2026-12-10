package console

import "strings"

func StoreGet[T any](key ...string) *T {
	StoreMutex.Lock()
	defer StoreMutex.Unlock()
	var exists bool
	var valueLocal any
	keyJoined := strings.Join(key, "/")
	if valueLocal, exists = StoreItems[keyJoined]; !exists {
		valueLocal = new(T)
		StoreItems[keyJoined] = valueLocal
	}
	return valueLocal.(*T)
}
