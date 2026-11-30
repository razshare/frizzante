package console

type IsKeyOptions struct {
	Event Event
	Key   []byte
}

func IsKey(options IsKeyOptions) bool {
	index := 0
	keysLength := len(options.Key)
	dataLength := len(options.Event.Data)
	if keysLength > dataLength {
		return false
	}
	for ; index < keysLength; index++ {
		if keysLength == 0 || options.Event.Data[index] != options.Key[index] {
			return false
		}
	}
	for ; index < dataLength; index++ {
		if options.Event.Data[index] != 0 {
			return false
		}
	}
	return true
}
