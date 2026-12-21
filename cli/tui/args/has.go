package args

func Has(key int) bool {
	val, _, rls := Values.Acquire()
	defer rls()
	return key < len(val)
}
