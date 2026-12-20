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
	"github.com/razshare/frizzante/v2/internal/project/lib/core/values"
)

func New(
	tik func(),
	thm console.Theme,
	efs embed.FS,
	flg program.Flags,
	h *history.Component,
	i *input.Component,
) *Component {
	const MenuCreateProjectId = 0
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
	var foc, setFoc = values.Async("")
	var msg, setMsg = values.Async("")
	var dev, setDev = values.Async(false)
	var crt, setCrt = values.Async(false)
	var cnf, setCnf = values.Async(false)
	var ist, setIst = values.Async(false)
	var upd, setUpd = values.Async(false)
	var mig, setMig = values.Async(false)
	var bld, setBld = values.Async(false)
	var pbl, setPbl = values.Async(false)
	var val, setVal = values.Async("")
	var pos, setPos = values.Async(0)
	var flt, setFlt = values.Async(make([]draw.MenuItem, 0))
	var its, _ = values.Async([]draw.MenuItem{
		{Id: MenuCreateProjectId, RenderValue: func() string {
			if crt() {
				return fmt.Sprintf("creating project...%s", animations.Frame("spinner", tik))
			}
			return "create project"
		}},
		{Id: MenuDev, RenderValue: func() string {
			if dev() {
				return fmt.Sprintf("dev server started...%s", animations.Frame("spinner/slow", tik))
			}
			return "start dev server"
		}},
		{Id: MenuConfigure, RenderValue: func() string {
			if cnf() {
				return fmt.Sprintf("configuring project...%s", animations.Frame("spinner", tik))
			}
			return "configure"
		}},
		{Id: MenuInstall, RenderValue: func() string {
			if ist() {
				return fmt.Sprintf("installing packages...%s", animations.Frame("spinner", tik))
			}
			return "install"
		}},
		{Id: MenuUpdate, RenderValue: func() string {
			if upd() {
				return fmt.Sprintf("updating packages...%s", animations.Frame("spinner", tik))
			}
			return "update"
		}},
		{Id: MenuMigrate, RenderValue: func() string {
			if mig() {
				return fmt.Sprintf("migrating database...%s", animations.Frame("spinner", tik))
			}
			return "migrate"
		}},
		{Id: MenuBuild, RenderValue: func() string {
			if bld() {
				return fmt.Sprintf("building project...%s", animations.Frame("spinner", tik))
			}
			return "build"
		}},
		{Id: MenuPrebuild, RenderValue: func() string {
			if pbl() {
				return fmt.Sprintf("running prebuild checkpoint...%s", animations.Frame("spinner", tik))
			}
			return "prebuild"
		}},
		{Id: MenuFocusHistory, RenderValue: func() string { return "focus history" }},
	})
	var src = func(val string) {
		var tmp []draw.MenuItem
		for _, it := range its() {
			if strings.Contains(it.RenderValue(), val) {
				tmp = append(tmp, it)
			}
		}
		setFlt(tmp)
		go tik()
	}
	var act = func(it draw.MenuItem) {
		if msg() == "skip_activate" {
			setMsg("")
			return
		}
		switch it.Id {
		case MenuCreateProjectId:
			defer setCrt(false)
			setCrt(true)
			var pnm string
			if pnm = i.Text("give the project a name"); pnm == "" {
				h.Failure("project name cannot be empty")
				return
			}
			go tik()
			if !actions.GenerateProject(h, i, efs, []string{}, pnm) {
				return
			}
		case MenuDev:
			if dev() {
				can()
				setDev(false)
				return
			}
			setDev(true)
			actions.Dev(ctx, h, *flg.Air, *flg.Bun, efs)
			h.Info("dev server stopped")
		case MenuConfigure:
			defer setCnf(false)
			setCnf(true)
			actions.ConfigureProject(context.Background(), h, *flg.Tags, *flg.Go, *flg.Bun, *flg.Air)
		case MenuInstall:
			defer setIst(false)
			setIst(true)
			actions.Install(context.Background(), h, *flg.Go, *flg.Bun)
		case MenuUpdate:
			defer setUpd(false)
			setUpd(true)
			// Noop.
		case MenuMigrate:
			defer setMig(false)
			setMig(true)
			actions.Migrate(context.Background(), h, *flg.Tags, *flg.Go, *flg.Bun, *flg.Output)
		case MenuBuild:
			defer setBld(false)
			setBld(true)
			actions.Build(context.Background(), h, *flg.Tags, *flg.Go, *flg.Bun, *flg.Output)
		case MenuPrebuild:
			defer setPbl(false)
			setPbl(true)
			actions.Prebuild(context.Background(), h, *flg.Tags, *flg.Go, *flg.Bun, *flg.Output)
		case MenuFocusHistory:
			setFoc("history")
		}
		go tik()
	}
	return &Component{
		Id: id,
		OnMount: func() {
			setFoc("menu")
			setFlt(its())
		},
		Update: func(ev events.Event) {
			if count := len(its()); count > 0 {
				setPos(pos() % count)
			} else {
				setPos(0)
			}
			if foc() == "menu" {
				switch true {
				case events.Is(ev, keys.Enter):
					for index, item := range its() {
						if item.Highlighted = index == pos(); !item.Highlighted {
							continue
						}
						setVal("")
						src("")
						go act(item)
						break
					}
				case events.Is(ev, keys.ArrowDown...):
					setPos((pos() + 1) % len(its()))
				case events.Is(ev, keys.ArrowUp...):
					if pos() <= 0 {
						setPos(len(its()) - 1)
					} else {
						setPos(pos() - 1)
					}
				case events.Is(ev, keys.Backspace):
					if count := len(val()); count > 0 {
						setVal(val()[:count-1])
						go src(val())
					}
				case events.Is(ev, keys.CtrlBackspace):
					if count := len(val()); count > 0 {
						var cutoff int
						for index := count - 1; index >= 0; index-- {
							if character := val()[index]; character == ' ' {
								cutoff = index
								break
							}

						}
						setVal(val()[:cutoff])
						go src(val())
					}
				default:
					if content := draw.Printable(string(ev.Data)); content != "" {
						setVal(val() + content)
						go src(val())
					}
				}
			}
		},
		Draw: func(ev events.Event) string {
			return draw.Menu(draw.MenuOptions{
				Title:    "menu",
				Theme:    thm,
				Disabled: foc() != "menu",
				Items:    flt(),
				Search:   val(),
				Position: pos(),
			})
		},
	}
}
