package sprint

import (
	"strings"
	"unicode/utf8"
)

func Wrap(value string, width int) []string {
	if width <= 0 {
		return strings.Split(value, "\n")
	}
	lines := strings.Split(value, "\n")
	result := make([]string, 0)
	for _, line := range lines {
		if line == "" {
			continue
		}
		if lineWidth := utf8.RuneCountInString(Printable(line)); lineWidth <= width {
			result = append(result, line)
			continue
		}
		words := strings.Fields(line)
		if len(words) == 0 {
			result = append(result, line)
			continue
		}
		cline := ""
		for _, word := range words {
			if cline == "" {
				cline = word
			} else if utf8.RuneCountInString(Printable(cline))+1+utf8.RuneCountInString(Printable(word)) <= width {
				cline += " " + word
			} else {
				result = append(result, cline)
				cline = word
			}
		}
		if cline != "" {
			result = append(result, cline)
		}
	}
	return result
}
