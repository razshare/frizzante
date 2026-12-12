package sprint

import (
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stack"
)

func Warning(theme console.Theme, args ...any) string {
	length := len(args)
	entries := make([]string, length+1)
	for i := range length {
		entries[i] = fmt.Sprintf("%s", args[i])
	}
	if trace := stack.Trace(); trace != "" {
		entries[length] = "\n" + stack.Trace()
	}
	return Message(theme.Warning, theme.WarningDark, theme.Warning, "WARNING", strings.Join(entries, ""))
}
