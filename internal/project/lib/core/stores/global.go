package stores

func Global[T any](id string) (get func() T, set func(val T)) {
	Values.Mutex.Lock()
	defer Values.Mutex.Unlock()
	var sto *Store[any]
	for _, it := range Values.Items {
		if it.Id == id {
			sto = it
			break
		}
	}
	if sto == nil {
		var val T
		sto = &Store[any]{Id: id, Value: val}
		Values.Items = append(Values.Items, sto)
	}
	get = func() (val T) {
		sto.Mutex.Lock()
		defer sto.Mutex.Unlock()
		val = sto.Value.(T)
		return
	}
	set = func(val T) {
		Values.Mutex.Lock()
		defer Values.Mutex.Unlock()
		sto.Value = val
	}
	return
}
