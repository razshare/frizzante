package stores

func Value[T any](id string) (get func() T, set func(T)) {
	Values.Mutex.Lock()
	defer Values.Mutex.Unlock()
	var store *Store[any]
	for _, value := range Values.Items {
		if value.Id == id {
			store = value
			break
		}
	}
	if store == nil {
		var value T
		store = &Store[any]{Id: id, Value: value}
		Values.Items = append(Values.Items, store)
	}
	get = func() (value T) {
		store.Mutex.Lock()
		defer store.Mutex.Unlock()
		value = store.Value.(T)
		return
	}
	set = func(value T) {
		Values.Mutex.Lock()
		defer Values.Mutex.Unlock()
		store.Value = value
		for _, subscriber := range store.Subscribers {
			subscriber(value)
		}
	}
	return
}
