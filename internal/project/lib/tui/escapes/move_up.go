package escapes

import "fmt"

func MoveUp(count int) string {
	if count <= 0 {
		return ""
	}
	return fmt.Sprintf("\033[%dA", count)
}
