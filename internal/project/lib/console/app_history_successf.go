package console

import (
	"fmt"
)

func AppHistorySuccessf(app *App, format string, args ...any) {
	AppHistorySuccess(app, fmt.Sprintf(format, args...))
}
