package storage

func Value[T any](key string) (get func() T, set func(T)) {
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
	set = func(value T) {
		Data.Mutex.Lock()
		defer Data.Mutex.Unlock()
		Data.Items[key] = value
	}
	return
}
