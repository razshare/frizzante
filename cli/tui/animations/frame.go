package animations

func Frame(id string) string {
	Map.Mutex.Lock()
	defer Map.Mutex.Unlock()
	animation := Map.Items[id]
	return animation.Frames[animation.Index]
}
