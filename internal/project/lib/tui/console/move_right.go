package console

import "fmt"

func MoveRight(count int) string {
	if count <= 0 {
		return ""
	}
	return fmt.Sprintf("\033[%dC", count)
}
