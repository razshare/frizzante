package storage

func Compose[T any](key string) (get func() T, update func(set func(value T) T)) {
	Data.Mutex.Lock()
	defer Data.Mutex.Unlock()
	get = func() (value T) {
		Data.Mutex.Lock()
		defer Data.Mutex.Unlock()
		if valueLocal, exists := Data.Items[key]; !exists {
			Data.Items[key] = value
		} else {
			value = valueLocal.(T)
		}
		return
	}
	update = func(set func(value T) T) {
		value := get()
		Data.Mutex.Lock()
		defer Data.Mutex.Unlock()
		value = set(value)
		Data.Items[key] = value
	}
	return
}
