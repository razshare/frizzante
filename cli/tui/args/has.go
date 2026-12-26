package args

func Has(key int) bool {
	val, rls := Values.Acquire()
	defer rls()
	return key < len(*val)
}
