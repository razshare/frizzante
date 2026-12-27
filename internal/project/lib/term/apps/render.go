package apps

import (
	"strings"
	"unicode/utf8"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/text"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/workspaces"
)

func Render(app *App, scr *workspaces.Workspace, val string) {
	const MoveToTopLeft = "\033[H"
	const ClearUntilEnd = "\033[0J"
	const MoveToColumnStart = "\x1b[1G"
	const ClearLine = "\x1b[2K"
	var bld strings.Builder
	var cnt []string
	var fcr bool
	defer func() {
		app.Content = cnt
		app.Height = scr.Height
		bld.Reset()
	}()
	for _, ch := range val {
		if ch == '\n' {
			if !fcr {
				bld.WriteRune('\r')
			}
			bld.WriteRune(ch)
			l := bld.String()
			llen := len(l)
			cnt = append(cnt, l[:llen-2])
			bld.Reset()
			continue
		}
		bld.WriteRune(ch)
		fcr = ch == '\r'
	}
	var off int
	if off = len(cnt) - scr.Height; off < 0 {
		off = 0
	}
	_ = off
	bld.WriteString("\r")
	bld.WriteString(MoveToTopLeft)
	for i := 0; i < len(cnt); i++ {
		if i < off {
			frm := cnt[i]
			if seq := strings.Join(text.RegexAnsi.FindAllString(frm, -1), ""); seq != "" {
				bld.WriteString(seq)
			}
			continue
		}
		frm := cnt[i]
		var exp string
		if i < len(app.Content) {
			exp = app.Content[i]
		}
		if dif := frm != exp || app.Height != scr.Height || off > 0; dif {
			bld.WriteString(ClearLine)
			bld.WriteString(frm)
		}
		if i+1 < len(cnt) {
			bld.WriteString(MoveToColumnStart)
			bld.WriteString(console.MoveDown(1))
		} else {
			bld.WriteString(MoveToColumnStart)
			bld.WriteString("\r")
			bld.WriteString(console.MoveRight(utf8.RuneCountInString(text.Printable(frm))))
		}
	}
	bld.WriteString(ClearUntilEnd)
	_, _ = app.Stdout.WriteString(bld.String())
}
