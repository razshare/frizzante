package console

import (
	"fmt"
	"strings"
)

func Dump(event Event) {
	items := make([]string, len(event.Data))
	for index, item := range event.Data {
		items[index] = fmt.Sprintf("%d", item)
	}
	Text(fmt.Sprintf("[%s] | hex: %02X\r\n", strings.Join(items, ", "), event.Data))
}
