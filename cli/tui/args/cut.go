package args

func Cut(off int) []string {
	var vals []string
	if vals = Values.Get(); off >= len(vals) {
		return make([]string, 0)
	}
	return vals[off:]
}
