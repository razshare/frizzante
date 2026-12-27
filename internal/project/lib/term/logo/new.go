package logo

import (
	"uuid"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/draw"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/events"
)

func New(thm console.Theme, val string) *Component {
	return &Component{
		Id: uuid.New().String(),
		Render: func(ev events.Event) string {
			return draw.Box(draw.BoxOptions{
				Theme:      thm,
				BorderType: draw.BoxTypeSecondary,
				ValueType:  draw.BoxTypePrimary,
				Value:      val,
			})
		},
	}
}
