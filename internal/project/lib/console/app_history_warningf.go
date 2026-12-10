package console

import (
	"fmt"
)

func AppHistoryWarningf(app *App, format string, args ...any) {
	AppHistoryWarning(app, fmt.Sprintf(format, args...))
}
