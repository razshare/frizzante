package animation

func Get(id string) string {
	Groups.Mutex.Lock()
	defer Groups.Mutex.Unlock()
	animation := Groups.Items[id]
	return animation.Frames[animation.Index]
}
