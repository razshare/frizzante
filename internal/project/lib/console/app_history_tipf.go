package console

import (
	"fmt"
)

func AppHistoryTipf(app *App, format string, args ...any) {
	AppHistoryTip(app, fmt.Sprintf(format, args...))
}
