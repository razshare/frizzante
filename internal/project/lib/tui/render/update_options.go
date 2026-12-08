package render

import "github.com/razshare/frizzante/v2/internal/project/lib/tui/events"

type UpdateOptions struct {
	Event         events.Event
	PreviousFrame Frame
	Content       string
}
