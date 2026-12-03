package console

import (
	"strings"
	"unicode"
)

func Logo(value string) string {
	var result strings.Builder
	for line := range strings.SplitSeq(value, "\n") {
		var trimmed string
		for _, character := range line {
			if unicode.IsControl(character) || unicode.Is(unicode.Cf, character) {
				continue
			}
			trimmed += string(character)
		}
		result.WriteString(strings.TrimSpace(line) + "\n")
	}
	return result.String()
}
