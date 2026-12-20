package animations

import (
	"time"
)

type Animation struct {
	Id      string
	Frames  []string
	Refresh time.Duration
	Index   int
	Booked  bool
}
