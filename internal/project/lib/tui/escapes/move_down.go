package escapes

import "fmt"

func MoveDown(count int) string {
	if count <= 0 {
		return ""
	}
	return fmt.Sprintf("\033[%dB", count)
}
