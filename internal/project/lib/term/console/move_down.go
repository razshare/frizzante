package console

import "fmt"

func MoveDown(c int) string {
	if c <= 0 {
		return ""
	}
	return fmt.Sprintf("\033[%dB", c)
}
