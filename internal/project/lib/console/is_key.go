package console

func IsKey(event Event, keys ...byte) bool {
	index := 0
	keysLength := len(keys)
	dataLength := len(event.Data)
	if keysLength > dataLength {
		return false
	}
	for ; index < keysLength; index++ {
		if keysLength == 0 || event.Data[index] != keys[index] {
			return false
		}
	}
	for ; index < dataLength; index++ {
		if event.Data[index] != 0 {
			return false
		}
	}
	return true
}
