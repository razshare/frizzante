package text

import (
	"strings"
	"unicode"
)

func Printable(val string) string {
	return strings.Map(func(chr rune) rune {
		if unicode.IsControl(chr) || unicode.Is(unicode.Cf, chr) {
			return -1
		}
		return chr
	}, RegexAnsi.ReplaceAllString(val, ""))
}
