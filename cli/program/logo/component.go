package logo

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/libraries"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/sprint"
)

func Component(theme console.Theme) libraries.Component {
	return libraries.Component{
		Render: func(event events.Event) string {
			return sprint.Box(sprint.BoxOptions{
				Theme:      theme,
				BorderType: sprint.BoxTypeSecondary,
				ValueType:  sprint.BoxTypePrimary,
				Value:      Data,
			})
		},
	}
}
