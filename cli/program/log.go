package program

import (
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/history"
)

func Log(value string) {
	State.Mutex.Lock()
	defer State.Mutex.Unlock()
	State.History = append(State.History, history.Item{
		CreatedAt: time.Now(),
		Value:     value,
	})
}
