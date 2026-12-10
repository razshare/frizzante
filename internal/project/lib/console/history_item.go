package console

import "time"

type HistoryItem struct {
	CreatedAt time.Time
	Value     string
}
