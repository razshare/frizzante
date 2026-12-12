package sprint

import (
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/stack"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
)

func Success(theme console.Theme, args ...any) string {
	length := len(args)
	entries := make([]string, length+1)
	for i := range length {
		entries[i] = fmt.Sprintf("%s", args[i])
	}
	if trace := stack.Trace(); trace != "" {
		entries[length] = "\n" + stack.Trace()
	}
	return Message(theme.Success, theme.SuccessDark, theme.Success, "SUCCESS", strings.Join(entries, ""))
}
