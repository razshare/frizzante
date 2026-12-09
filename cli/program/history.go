package program

import "github.com/razshare/frizzante/v2/internal/project/lib/tui/history"

func History(options HistoryOptions) string {
	if length := len(State.History); length <= 0 {
		return ""
	}
	return history.New(history.Options{
		Id:    "TRACE",
		Theme: options.Theme,
		Items: State.History,
	})
}
