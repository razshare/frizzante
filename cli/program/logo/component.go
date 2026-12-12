package logo

import (
	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/sprint"
)

func Component(theme console.Theme) components.Component {
	return components.Component{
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
