package program

import (
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/spinners"
)

func Spinner(options SpinnerOptions) string {
	if len(State.PendingMessages) <= 0 {
		return ""
	}
	theme := options.Theme
	return spinners.New(spinners.Options{
		Id:       "pending...",
		Frames:   []string{"⯌ ", "⯏ ", "⯎ ", "⯍ "},
		Messages: State.PendingMessages,
		Theme:    theme,
		OnDrawEnd: func() {
			go func() {
				time.Sleep(1 * time.Second)
				Tick()
				_ = "done"
			}()
		},
	})
}
