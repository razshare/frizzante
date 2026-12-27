package draw

import (
	"fmt"
	"strings"
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/events"
)

func Dump(ev events.Event) string {
	its := make([]string, len(ev.Data))
	for i, it := range ev.Data {
		its[i] = fmt.Sprintf("%d", it)
	}
	return fmt.Sprintf("[%s] | hex: %02X | %s\n", strings.Join(its, ", "), ev.Data, time.Now())
}
