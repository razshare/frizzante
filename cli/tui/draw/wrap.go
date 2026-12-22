package draw

import "strings"

func Wrap(bw bool, wdt int, val string) string {
	return strings.Join(WrapIntoLines(bw, wdt, val), "\n")
}
