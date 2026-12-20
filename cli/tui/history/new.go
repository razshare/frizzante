package history

import (
	"strings"
	"uuid"

	"github.com/razshare/frizzante/v2/cli/tui/animations"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/draw"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/cli/tui/windows"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/text"
)

func New(
	tik events.Ticker,
	thm console.Theme,
	h int,
	foc stores.Store[string],
	msg stores.Store[string],
) *Component {
	var pos = stores.New(0)
	var dsb = stores.New(false)
	var lns = stores.New(make([]draw.HistoryItemLine, 0))
	var prev = stores.New(windows.Window[draw.HistoryItemLine]{})
	var its = stores.New(make([]string, 0))
	var scs console.Success = func(msg string) {
		its.Set(append(its.Get(), draw.Success(thm, msg)))
		go tik()
	}
	var fal console.Failure = func(msg string) {
		its.Set(append(its.Get(), draw.Failure(thm, msg)))
		go tik()
	}
	var war console.Warning = func(msg string) {
		its.Set(append(its.Get(), draw.Warning(thm, msg)))
		go tik()
	}
	var tip console.Tip = func(msg string) {
		its.Set(append(its.Get(), draw.Tip(thm, msg)))
		go tik()
	}
	var inf console.Info = func(msg string) {
		its.Set(append(its.Get(), draw.Info(thm, msg)))
		go tik()
	}
	var dac = func() {
		foc.Set("menu")
		msg.Set("skip_activate")
		go tik()
	}
	return &Component{
		Id:      uuid.New().String(),
		Failure: fal,
		Success: scs,
		Info:    inf,
		Tip:     tip,
		Warning: war,
		Exclude: func() bool { return len(its.Get()) == 0 },
		Update: func(ev events.Event) {
			var llns []draw.HistoryItemLine
			for _, con := range its.Get() {
				if trm := strings.TrimSpace(text.Printable(con)); trm == "" {
					continue
				}
				var it draw.HistoryItem
				for ln := range strings.SplitSeq(con, "\n") {
					it.Height++
					it.Lines = append(it.Lines, ln)
					llns = append(llns, draw.HistoryItemLine{Item: &it, Value: ln})
				}
			}
			lns.Set(llns)
			c := len(llns)
			if dsb.Set(foc.Get() != "history"); dsb.Get() {
				pos.Set(c - 1)
				return
			}
			switch true {
			case events.Is(ev, keys.Escape),
				events.Is(ev, keys.Enter):
				go dac()
			case events.Is(ev, keys.ArrowDown...):
				pos.Set((pos.Get() + 1) % c)
			case events.Is(ev, keys.ArrowUp...):
				if pos.Set(pos.Get() - 1); pos.Get() < 0 {
					pos.Set(c - 1)
				}
			}
		},
		Draw: func(ev events.Event) string {
			var ptr string
			if dsb.Get() {
				ptr = "▶"
			} else {
				ptr = animations.Frame("pointer", tik)
			}
			return draw.History(draw.HistoryOptions{
				Title:    "history",
				Pointer:  ptr,
				Disabled: dsb.Get(),
				Lines:    lns.Get(),
				Height:   h,
				Theme:    thm,
				Position: pos.Get(),
				Previous: prev,
			})
		},
	}
}
