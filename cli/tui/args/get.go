package args

func Get(key int) string {
	val, rls := Values.Acquire()
	defer rls()
	if key < len(*val) {
		return (*val)[key]
	}
	return ""
}
