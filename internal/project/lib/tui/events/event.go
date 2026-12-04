package events

import (
	"strings"
	"time"
)

type Event struct {
	Width   int
	Height  int
	Data    []byte
	Type    EventType
	Builder *strings.Builder
	Ticker  *time.Ticker
	Render  func()
}
