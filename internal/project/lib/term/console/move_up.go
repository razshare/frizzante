package console

import "fmt"

func MoveUp(c int) string {
	if c <= 0 {
		return ""
	}
	return fmt.Sprintf("\033[%dA", c)
}
