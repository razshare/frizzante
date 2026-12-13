package sprint

import (
	"strings"
	"unicode"

	"github.com/razshare/frizzante/v2/cli/tui/console"
)

func Printable(value string) string {
	return strings.Map(func(character rune) rune {
		if unicode.IsControl(character) || unicode.Is(unicode.Cf, character) {
			return -1
		}
		return character
	}, console.RegexAnsi.ReplaceAllString(value, ""))
}
