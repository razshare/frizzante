package logo

import (
	"uuid"

	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/draw"
	"github.com/razshare/frizzante/v2/cli/tui/events"
)

func New(thm console.Theme) *Component {
	return &Component{
		Id: uuid.New().String(),
		Render: func(ev events.Event) string {
			return draw.Box(draw.BoxOptions{
				Theme:      thm,
				BorderType: draw.BoxTypeSecondary,
				ValueType:  draw.BoxTypePrimary,
				Value:      Data,
			})
		},
	}
}
