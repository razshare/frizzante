package console

import (
	"fmt"
	"strings"
)

func AppEventDump(event AppEvent) (value string) {
	items := make([]string, len(event.Data))
	for index, item := range event.Data {
		items[index] = fmt.Sprintf("%d", item)
	}
	return fmt.Sprintf("[%s] | hex: %02X\n", strings.Join(items, ", "), event.Data)
}
