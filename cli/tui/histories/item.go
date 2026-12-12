package histories

import "time"

type Item struct {
	CreatedAt time.Time
	Value     string
}
