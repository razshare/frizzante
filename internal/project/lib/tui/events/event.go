package events

import (
	"time"
)

type Event struct {
	Width  int
	Height int
	Data   []byte
	Type   EventType
	Ticker *time.Ticker
}
