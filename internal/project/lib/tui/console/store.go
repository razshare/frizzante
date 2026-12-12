package console

import "strings"

func Store[T any](key ...string) (value T, set func(T)) {
	StorageMutex.Lock()
	defer StorageMutex.Unlock()
	keyJoined := strings.Join(key, "/")
	if valueLocal, exists := StorageItems[keyJoined]; !exists {
		StorageItems[keyJoined] = value
	} else {
		value = valueLocal.(T)
	}
	set = func(value T) {
		StorageMutex.Lock()
		defer StorageMutex.Unlock()
		StorageItems[keyJoined] = value
	}
	return
}
