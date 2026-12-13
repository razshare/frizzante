package sprint

import "strings"

func Wrap(breakWords bool, width int, value string) string {
	return strings.Join(WrapIntoLines(breakWords, width, value), "\n")
}
