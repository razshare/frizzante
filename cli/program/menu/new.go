package menu

import (
	"context"
	"embed"
	"fmt"
	"strings"
	"uuid"

	"github.com/razshare/frizzante/v2/cli/program"
	"github.com/razshare/frizzante/v2/cli/program/actions"
	"github.com/razshare/frizzante/v2/cli/tui/animations"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/draw"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/history"
	"github.com/razshare/frizzante/v2/cli/tui/input"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/cli/tui/windows"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/text"
)

func New(
	tik events.Ticker,
	thm console.Theme,
	efs embed.FS,
	flg program.Flags,
	h *history.Component,
	i *input.Component,
	foc stores.Store[string],
	msg stores.Store[string],
) *Component {
	const MenuCreateProject = 0
	const MenuDev = 1
	const MenuConfigure = 2
	const MenuInstall = 3
	const MenuUpdate = 4
	const MenuMigrate = 5
	const MenuBuild = 6
	const MenuPrebuild = 7
	const MenuFocusHistory = 8
	var id = uuid.New().String()
	var ctx, can = context.WithCancel(context.Background())
	var prev = stores.New(windows.Window[draw.MenuItem]{})
	var dsb = stores.New(false)
	var dev = stores.New(false)
	var cre = stores.New(false)
	var con = stores.New(false)
	var ins = stores.New(false)
	var upd = stores.New(false)
	var mig = stores.New(false)
	var bld = stores.New(false)
	var pbl = stores.New(false)
	var val = stores.New("")
	var pos = stores.New(0)
	var fltrd = stores.New(make([]draw.MenuItem, 0))
	var its = stores.New([]draw.MenuItem{
		{Id: MenuCreateProject, RenderValue: func() string {
			if cre.Get() {
				return fmt.Sprintf("creating project...%s", animations.Frame("spinner", tik))
			}
			return "create project"
		}},
		{Id: MenuDev, RenderValue: func() string {
			if dev.Get() {
				return fmt.Sprintf("dev server started...%s", animations.Frame("spinner/slow", tik))
			}
			return "start dev server"
		}},
		{Id: MenuConfigure, RenderValue: func() string {
			if con.Get() {
				return fmt.Sprintf("configuring project...%s", animations.Frame("spinner", tik))
			}
			return "configure"
		}},
		{Id: MenuInstall, RenderValue: func() string {
			if ins.Get() {
				return fmt.Sprintf("installing packages...%s", animations.Frame("spinner", tik))
			}
			return "install"
		}},
		{Id: MenuUpdate, RenderValue: func() string {
			if upd.Get() {
				return fmt.Sprintf("updating packages...%s", animations.Frame("spinner", tik))
			}
			return "update"
		}},
		{Id: MenuMigrate, RenderValue: func() string {
			if mig.Get() {
				return fmt.Sprintf("migrating database...%s", animations.Frame("spinner", tik))
			}
			return "migrate"
		}},
		{Id: MenuBuild, RenderValue: func() string {
			if bld.Get() {
				return fmt.Sprintf("building project...%s", animations.Frame("spinner", tik))
			}
			return "build"
		}},
		{Id: MenuPrebuild, RenderValue: func() string {
			if pbl.Get() {
				return fmt.Sprintf("running prebuild checkpoint...%s", animations.Frame("spinner", tik))
			}
			return "prebuild"
		}},
		{Id: MenuFocusHistory, RenderValue: func() string { return "focus history" }},
	})
	var src = func(val string) {
		var tmp []draw.MenuItem
		for _, it := range its.Get() {
			if strings.Contains(it.RenderValue(), val) {
				tmp = append(tmp, it)
			}
		}
		if len(tmp) != len(its.Get()) {
			pos.Set(0)
		}
		fltrd.Set(tmp)
	}
	var act = func(it draw.MenuItem) {
		if msg.Get() == "skip_activate" {
			msg.Set("")
			return
		}
		switch it.Id {
		case MenuCreateProject:
			defer cre.Set(false)
			cre.Set(true)
			var pnm string
			if pnm = i.Text("give the project a name"); pnm == "" {
				h.Failure("project name cannot be empty")
				return
			}
			go tik()
			if !actions.GenerateProject(h, i, efs, []string{}, pnm) {
				return
			}
			go tik()
		case MenuDev:
			if dev.Get() {
				can()
				dev.Set(false)
				return
			}
			dev.Set(true)
			actions.Dev(ctx, h, *flg.Air, *flg.Bun, efs)
			h.Info("dev server stopped")
			go tik()
		case MenuConfigure:
			defer con.Set(false)
			con.Set(true)
			actions.ConfigureProject(context.Background(), h, *flg.Tags, *flg.Go, *flg.Bun, *flg.Air)
			go tik()
		case MenuInstall:
			defer ins.Set(false)
			ins.Set(true)
			actions.Install(context.Background(), h, *flg.Go, *flg.Bun)
			go tik()
		case MenuUpdate:
			defer upd.Set(false)
			upd.Set(true)
			go tik()
			// Noop.
		case MenuMigrate:
			defer mig.Set(false)
			mig.Set(true)
			actions.Migrate(context.Background(), h, *flg.Tags, *flg.Go, *flg.Bun, *flg.Output)
			go tik()
		case MenuBuild:
			defer bld.Set(false)
			bld.Set(true)
			actions.Build(context.Background(), h, *flg.Tags, *flg.Go, *flg.Bun, *flg.Output)
			go tik()
		case MenuPrebuild:
			defer pbl.Set(false)
			pbl.Set(true)
			actions.Prebuild(context.Background(), h, *flg.Tags, *flg.Go, *flg.Bun, *flg.Output)
			go tik()
		case MenuFocusHistory:
			foc.Set("history")
			go tik()
		}
	}
	return &Component{
		Id: id,
		OnMount: func() {
			foc.Set("menu")
			fltrd.Set(its.Get())
		},
		Update: func(ev events.Event) {
			dsb.Set(foc.Get() != "menu")
			if count := len(its.Get()); count > 0 {
				pos.Set(pos.Get() % count)
			} else {
				pos.Set(0)
			}
			if !dsb.Get() {
				switch true {
				case events.Is(ev, keys.Enter):
					for index, item := range its.Get() {
						if item.Highlighted = index == pos.Get(); !item.Highlighted {
							continue
						}
						val.Set("")
						src("")
						go act(item)
						break
					}
				case events.Is(ev, keys.ArrowDown...):
					pos.Set((pos.Get() + 1) % len(fltrd.Get()))
				case events.Is(ev, keys.ArrowUp...):
					if pos.Get() <= 0 {
						pos.Set(len(fltrd.Get()) - 1)
					} else {
						pos.Set(pos.Get() - 1)
					}
				case events.Is(ev, keys.Backspace):
					pval, setPval, rlsPval := val.Acquire()
					if count := len(pval); count > 0 {
						pval = pval[:count-1]
						src(pval)
					}
					setPval(pval)
					rlsPval()
				case events.Is(ev, keys.CtrlBackspace):
					pval, setPval, rlsPval := val.Acquire()
					if count := len(pval); count > 0 {
						var cutoff int
						for index := count - 1; index >= 0; index-- {
							if character := pval[index]; character == ' ' {
								cutoff = index
								break
							}
						}
						pval = pval[:cutoff]
						src(pval)
					}
					setPval(pval)
					rlsPval()
				default:
					if content := text.Printable(string(ev.Data)); content != "" {
						val.Set(val.Get() + content)
						src(val.Get())
					}
				}
			}
		},
		Draw: func(ev events.Event) string {
			return draw.Menu(draw.MenuOptions{
				Title:    "menu",
				Theme:    thm,
				Disabled: dsb.Get(),
				Items:    fltrd.Get(),
				Search:   val.Get(),
				Position: pos.Get(),
				Previous: prev,
			})
		},
	}
}
