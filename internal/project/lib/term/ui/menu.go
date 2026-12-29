package ui

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/stores"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/animations"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/apps"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/args"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/components"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/draw"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/input"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/layouts/stacks"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/logo"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/menu"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/workspaces"
)

func Menu(cfg MenuConfigurator) {
	var stk *stacks.Stack
	var h *history.Component
	alias := func(val string) (id string) {
		switch val {
		case "c":
			id = "create"
		case "v":
			id = "version"
		default:
			id = val
		}
		return
	}
	fil := "•"
	cod := stores.New(0)
	ws := workspaces.New()
	ctxv, canv := context.WithCancel(context.Background())
	ctx := stores.New(ctxv)
	can := stores.New(canv)
	foc := stores.New("")
	dis := make(chan events.Event, 1)
	tik := func() { events.Tick(dis) }
	flag.Parse()
	args.Parse()
	if args.Get(0) == "ui" {
		cnf := cfg(MenuScope{
			Ticker:      tik,
			Interactive: true,
			Code:        cod,
			Focus:       foc,
			Context:     ctx,
			Cancel: func() {
				can.Get()()
				ctxv, canv = context.WithCancel(context.Background())
				ctx.Set(ctxv)
				can.Set(canv)
			},
		})
		de := cnf.DumpEvent
		var wdt int
		if wdt = cnf.Width; wdt <= 0 {
			wdt = 73
		}
		var hh int
		if hh = cnf.HistoryHeight; hh <= 0 {
			hh = 4
		}
		var mh int
		if mh = cnf.MenuHeight; mh <= 0 {
			mh = 4
		}
		in := cnf.In
		out := cnf.Out
		logd := cnf.Logo
		var err error
		var app *apps.App
		if app, err = apps.New(dis, in, out); err != nil {
			log.Fatal(err)
		}
		thm := cnf.Theme
		i := input.New(tik, thm, fil, wdt)
		l := logo.New(thm, logd)
		stk = stacks.New()
		h = history.New("history", "history", tik, thm, foc, fil, wdt, hh)
		its := cnf.Init(h, i)
		m := menu.New("menu", "menu", tik, thm, foc, fil, wdt, mh, its)
		foc.Subscribe(func(val string) {
			if val == "" {
				foc.Set("menu")
			}
		})
		animations.Register("pointer", 1*time.Second, "▶", "▷")
		animations.Register("spinner", 300*time.Millisecond, "⯌ ", "⯏ ", "⯎ ", "⯍ ")
		animations.Register("spinner/slow", 2*time.Second, "⯌ ", "⯏ ", "⯎ ", "⯍ ")
		workspaces.Append(ws, &components.Component{
			Update: func(ev events.Event) {
				if events.Is(ev, keys.CtrlC) {
					if cfn := can.Get(); cfn != nil {
						cfn()
					}
					commands.Group.Wait()
					apps.Stop(app)
					os.Exit(0)
				}
			},
		})
		workspaces.Append(ws, &l.Component)
		workspaces.Append(ws, &h.Component)
		workspaces.Append(ws, &m.Component)
		workspaces.Append(ws, &i.Component)
		if de {
			workspaces.Append(ws, &components.Component{
				Render: func(ev events.Event) string {
					return draw.Dump(ev)
				},
			})
		}
		apps.Start(app, dis, ws, stk.Layout)
		apps.Stop(app)
		return
	}
	sig, stp := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
		syscall.SIGKILL,
	)
	defer stp()
	tik = func() {}
	cfv := cfg(MenuScope{
		Ticker:  tik,
		Code:    cod,
		Focus:   foc,
		Context: ctx,
		Cancel: func() {
			fn, rls := can.Acquire()
			defer rls()
			(*fn)()
			ctxv, canv = context.WithCancel(context.Background())
			ctx.Set(ctxv)
			can.Set(canv)
		},
	})
	out := cfv.Out
	thm := cfv.Theme
	var wdt int
	if wdt = cfv.Width; wdt <= 0 {
		wdt = 73
	}
	h = history.Proxy(thm, out)
	i := input.New(tik, thm, fil, wdt)
	its := cfv.Init(h, i)
	for _, it := range its {
		if it != nil && it.Id == alias(args.Get(0)) {
			var group sync.WaitGroup
			group.Go(func() {
				<-sig.Done()
				if cfn := can.Get(); cfn != nil {
					cfn()
				}
				commands.Group.Wait()
				os.Exit(0)
			})
			if it.OnActivate != nil {
				it.OnActivate()
			}
			os.Exit(cod.Get())
		}
	}
	flag.PrintDefaults()
	lst := make([]*menu.Item, 0)
	lst = append(lst, its...)
	lst = append(lst, &menu.Item{Id: "ui", Description: "enters tui mode"})
	for _, it := range lst {
		id := strings.ReplaceAll(strings.ReplaceAll(it.Id, "\r", ""), "\n", " ")
		println(fmt.Sprintf(
			"  %s%s%s%s",
			draw.Color(thm.Primary), draw.Bold, id, draw.Bleach,
		))
		if it.Description != "" {
			for ln := range strings.SplitSeq(it.Description, "\n") {
				println(fmt.Sprintf(
					"        %s%s%s",
					draw.Color(thm.Hint), strings.TrimSpace(ln), draw.Bleach,
				))
			}
		}
	}
}
