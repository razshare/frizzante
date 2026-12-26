package logo

import (
	"uuid"

	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/draw"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
)

func New(thm console.Theme, he stores.Store[bool]) *Component {
	return &Component{
		Id: uuid.New().String(),
		//Exclude: he.Get,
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
