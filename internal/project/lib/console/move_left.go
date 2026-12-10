package console

import "fmt"

func MoveLeft(count int) string {
	if count <= 0 {
		return ""
	}
	return fmt.Sprintf("\033[%dD", count)
}
