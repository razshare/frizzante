package console

func AppEventIs(event AppEvent, key ...byte) bool {
	index := 0
	keysLength := len(key)
	dataLength := len(event.Data)
	if keysLength > dataLength {
		return false
	}
	for ; index < keysLength; index++ {
		if keysLength == 0 || event.Data[index] != key[index] {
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
