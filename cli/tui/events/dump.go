package events

import (
	"fmt"
	"strings"
	"time"
)

func Dump(event Event) (value string) {
	items := make([]string, len(event.Data))
	for index, item := range event.Data {
		items[index] = fmt.Sprintf("%d", item)
	}
	return fmt.Sprintf("[%s] | hex: %02X | %s\n", strings.Join(items, ", "), event.Data, time.Now())
}
