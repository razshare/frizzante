package events

import "strings"

type Event struct {
	Width   int
	Height  int
	Data    []byte
	Type    EventType
	Builder *strings.Builder
}
