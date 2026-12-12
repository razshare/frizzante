package logo

import (
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/libraries"
	"github.com/razshare/frizzante/v2/cli/tui/sprint"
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
