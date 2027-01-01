package console

import "fmt"

func MoveLeft(c int) string {
	if c <= 0 {
		return ""
	}
	return fmt.Sprintf("\033[%dD", c)
}
