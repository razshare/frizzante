package histories

func Add(history *History, value string) {
	history.Mutex.Lock()
	defer history.Mutex.Unlock()
	history.Items = append(history.Items, value)
	return
}
