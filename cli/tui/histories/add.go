package histories

import (
	"time"
)

func Add(history *History, value string) {
	history.Mutex.Lock()
	defer history.Mutex.Unlock()
	history.Items = append(history.Items, Item{CreatedAt: time.Now(), Value: value})
	return
}
