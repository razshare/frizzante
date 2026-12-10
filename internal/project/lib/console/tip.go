package console

import (
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/stack"
)

func Tip(theme Theme, args ...any) string {
	length := len(args)
	entries := make([]string, length+1)
	for i := range length {
		entries[i] = fmt.Sprintf("%s", args[i])
	}
	if trace := stack.Trace(); trace != "" {
		entries[length] = "\n" + stack.Trace()
	}
	return Status(theme.Tip, theme.TipDark, theme.Tip, "TIP", strings.Join(entries, ""))
}
