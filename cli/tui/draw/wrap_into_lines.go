package draw

import (
	"strings"
	"unicode/utf8"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/text"
)

func WrapIntoLines(breakWords bool, width int, value string) []string {
	if width <= 0 {
		return strings.Split(value, "\n")
	}
	lines := strings.Split(value, "\n")
	result := make([]string, 0)
	for _, line := range lines {
		if line == "" {
			continue
		}
		var lineWidth int
		if lineWidth = utf8.RuneCountInString(text.Printable(line)); lineWidth <= width {
			result = append(result, line)
			continue
		}
		if !breakWords {
			for index := 0; index < lineWidth; index += width {
				if index < lineWidth {
					if end := index + width; end <= lineWidth {
						valueLocal := line[index:end]
						result = append(result, valueLocal)
						continue
					}
				}
				valueLocal := line[index:]
				result = append(result, valueLocal)
			}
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
			} else if utf8.RuneCountInString(text.Printable(cline))+1+utf8.RuneCountInString(text.Printable(word)) <= width {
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
