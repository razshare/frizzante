package console

import (
	"fmt"
)

func AppHistoryInfof(app *App, format string, args ...any) {
	AppHistoryInfo(app, fmt.Sprintf(format, args...))
}
