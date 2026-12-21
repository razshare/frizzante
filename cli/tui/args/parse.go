package args

import "flag"

func Parse() {
	vals := flag.Args()
	Values.Set(vals)
}
