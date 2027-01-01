package events

func Is(ev Event, key ...byte) bool {
	idx := 0
	kl := len(key)
	dl := len(ev.Data)
	if kl > dl {
		return false
	}
	for ; idx < kl; idx++ {
		if kl == 0 || ev.Data[idx] != key[idx] {
			return false
		}
	}
	for ; idx < dl; idx++ {
		if ev.Data[idx] != 0 {
			return false
		}
	}
	return true
}
