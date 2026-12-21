package actions

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/history"
	"github.com/razshare/frizzante/v2/cli/tui/input"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func GenerateProject(
	hst *history.Component, inp *input.Component,
	efs embed.FS, ign []string, pnm string,
	stct bool,
) (ok bool) {
	if !Copy(hst, inp, efs, ign, "internal/project", pnm, stct) {
		return
	}
	if !files.IsFile(filepath.Join(pnm, "go.mod")) {
		if err := os.WriteFile(
			filepath.Join(pnm, "go.mod"),
			[]byte("module main\n\ngo 1.27"),
			os.ModePerm,
		); err != nil {
			hst.Failure(err.Error())
			return
		}
	}
	if !FixImports(hst, pnm) {
		return
	}
	hst.Success(fmt.Sprintf("project %s created with success!", pnm))
	st1 := fmt.Sprintf("1. cd %s", pnm)
	st2 := fmt.Sprintf("2. frizzante configure")
	st3 := fmt.Sprintf("3. frizzante migrate")
	st4 := fmt.Sprintf("4. frizzante dev")
	c1 := len(st1)
	c2 := len(st2)
	c3 := len(st3)
	c4 := len(st4)
	w := max(c1, c2)
	p1 := strings.Repeat(" ", w-c1)
	p2 := strings.Repeat(" ", w-c2)
	p3 := strings.Repeat(" ", w-c3)
	p4 := strings.Repeat(" ", w-c4)
	cm1 := fmt.Sprintf("%s#changes directory to %s", p1, pnm)
	cm2 := fmt.Sprintf("%s#configures the project", p2)
	cm3 := fmt.Sprintf("%s#migrates local database", p3)
	cm4 := fmt.Sprintf("%s#starts development mode", p4)
	hst.Tip(strings.Join([]string{
		"## next steps",
		fmt.Sprintf("%s %s", st1, cm1),
		fmt.Sprintf("%s %s", st2, cm2),
		fmt.Sprintf("%s %s", st3, cm3),
		fmt.Sprintf("%s %s", st4, cm4),
	}, "\n"))
	ok = true
	return
}
