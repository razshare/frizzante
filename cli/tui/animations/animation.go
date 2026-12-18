package animations

import (
	"sync"
	"time"
)

type Animation struct {
	Id      string
	Mutex   sync.Mutex
	Frames  []string
	Refresh time.Duration
}
