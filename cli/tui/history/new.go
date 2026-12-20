package history

import (
	"sync"
	"uuid"

	"github.com/razshare/frizzante/v2/cli/tui/animations"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/draw"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
)

func New(tik func(), thm console.Theme, h int) *Component {
	foc, setFoc := stores.Global[string]("app/focus")
	_, setMsg := stores.Global[string]("app/message")
	var its []string
	var mut sync.Mutex
	var scs console.Success = func(msg string) {
		mut.Lock()
		defer mut.Unlock()
		its = append(its, draw.Success(thm, msg))
		go tik()
	}
	var fal console.Failure = func(msg string) {
		mut.Lock()
		defer mut.Unlock()
		its = append(its, draw.Failure(thm, msg))
		go tik()
	}
	var war console.Warning = func(msg string) {
		mut.Lock()
		defer mut.Unlock()
		its = append(its, draw.Failure(thm, msg))
		go tik()
	}
	var tip console.Tip = func(msg string) {
		mut.Lock()
		defer mut.Unlock()
		its = append(its, draw.Tip(thm, msg))
		go tik()
	}
	var inf console.Info = func(msg string) {
		mut.Lock()
		defer mut.Unlock()
		its = append(its, draw.Info(thm, msg))
		go tik()
	}
	return &Component{
		Id:      uuid.New().String(),
		Failure: fal,
		Success: scs,
		Info:    inf,
		Tip:     tip,
		Warning: war,
		Exclude: func() bool { return len(its) == 0 },
		Draw: func(ev events.Event) string {
			dsb := foc() != "history"
			var ptr string
			if dsb {
				ptr = "▶"
			} else {
				ptr = animations.Frame("pointer", tik)
			}
			return draw.History(draw.HistoryOptions{
				Title:    "history",
				Pointer:  ptr,
				Disabled: dsb,
				Items:    its,
				Height:   h,
				Theme:    thm,
				Event:    ev,
				OnDeactivate: func() {
					setFoc("menu")
					setMsg("skip_activate")
				},
			})
		},
	}
}
