package text

import "strings"

func Wrap(brk bool, wdt int, val string) string {
	return strings.Join(WrapIntoLines(brk, wdt, val), "\n")
}
