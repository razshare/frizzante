package console

import "github.com/razshare/frizzante/v2/internal/project/lib/tui/events"

type Render func(event *events.Event, content string)
