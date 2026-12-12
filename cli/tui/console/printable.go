package console

import (
	"strings"
	"unicode"
)

func Printable(value string) string {
	return strings.Map(func(character rune) rune {
		if unicode.IsControl(character) || unicode.Is(unicode.Cf, character) {
			return -1
		}
		return character
	}, RegexAnsi.ReplaceAllString(value, ""))
}
