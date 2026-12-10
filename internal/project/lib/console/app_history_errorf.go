package console

import (
	"fmt"
)

func AppHistoryErrorf(app *App, format string, args ...any) {
	AppHistoryError(app, fmt.Sprintf(format, args...))
}
