package console

import "fmt"

func MoveUp(count int) string {
	return fmt.Sprintf("\033[%dA", count)
}
