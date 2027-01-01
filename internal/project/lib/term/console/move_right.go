package console

import "fmt"

func MoveRight(c int) string {
	if c <= 0 {
		return ""
	}
	return fmt.Sprintf("\033[%dC", c)
}
