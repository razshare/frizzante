package console

import "fmt"

func MoveTo(x, y int) string {
	return fmt.Sprintf("\x1b[%d;%dH", y, x)
}
