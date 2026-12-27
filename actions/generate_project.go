package actions

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/input"
)

func GenerateProject(
	h *history.Component, i *input.Component,
	efs embed.FS, ign []string, pnm, pty string,
	intr bool,
) (ok bool) {
	type ProjectType string
	const WebProject ProjectType = "web"
	const TermProject ProjectType = "term"
	ty := ProjectType(pty)
	if ty == "" {
		if intr {
			ty = ProjectType(i.SingleChoice("what type of project are you creating?", []input.Option{
				{Value: string(WebProject), Label: "web project"},
				{Value: string(TermProject), Label: "terminal project"},
			}))
		} else {
			ty = WebProject
		}
	}
	switch ty {
	case WebProject:
		if !Copy(h, i, efs, append(ign,
			"internal/project/starters",
			"internal/project/lib/term",
		), "internal/project", pnm, intr) {
			return
		}
		if !Copy(h, i, efs, make([]string, 0), "internal/project/starters/web/main.go", filepath.Join(pnm, "main.go"), intr) {
			return
		}
		if !Copy(h, i, efs, make([]string, 0), "internal/project/starters/web/makefile", filepath.Join(pnm, "makefile"), intr) {
			return
		}
		if !Copy(h, i, efs, make([]string, 0), "internal/project/starters/web/queries.sql", filepath.Join(pnm, "queries.sql"), intr) {
			return
		}
		if !Copy(h, i, efs, make([]string, 0), "internal/project/starters/web/schema.sql", filepath.Join(pnm, "schema.sql"), intr) {
			return
		}
		if !Copy(h, i, efs, make([]string, 0), "internal/project/starters/web/sqlc.yaml", filepath.Join(pnm, "sqlc.yaml"), intr) {
			return
		}
		if !Copy(h, i, efs, make([]string, 0), "internal/project/starters/web/README.md", filepath.Join(pnm, "README.md"), intr) {
			return
		}
		if !Copy(h, i, efs, make([]string, 0), "internal/project/starters/web/.vscode", filepath.Join(pnm, ".vscode"), intr) {
			return
		}
		if !Copy(h, i, efs, make([]string, 0), "internal/project/starters/web/.zed", filepath.Join(pnm, ".zed"), intr) {
			return
		}
		if !Copy(h, i, efs, make([]string, 0), "internal/project/starters/web/.air.toml", filepath.Join(pnm, ".air.toml"), intr) {
			return
		}
	case TermProject:
		if !Copy(h, i, efs, append(ign,
			"internal/project/starters",
			"internal/project/lib/routes",
			"internal/project/lib/schema",
			"internal/project/lib/web",
			"internal/project/lib/ssr",
			"internal/project/lib/csr",
			"internal/project/lib/db",
			"internal/project/types",
			"internal/project/migrate",
			"internal/project/app",
		), "internal/project", pnm, intr) {
			return
		}
		if !Copy(h, i, efs, make([]string, 0), "internal/project/starters/term/main.go", filepath.Join(pnm, "main.go"), intr) {
			return
		}
		if !Copy(h, i, efs, make([]string, 0), "internal/project/starters/term/makefile", filepath.Join(pnm, "makefile"), intr) {
			return
		}
		if !Copy(h, i, efs, make([]string, 0), "internal/project/starters/term/README.md", filepath.Join(pnm, "README.md"), intr) {
			return
		}
		if !Copy(h, i, efs, make([]string, 0), "internal/project/starters/term/logo.txt", filepath.Join(pnm, "logo.txt"), intr) {
			return
		}
		if !Copy(h, i, efs, make([]string, 0), "internal/project/starters/term/.vscode", filepath.Join(pnm, ".vscode"), intr) {
			return
		}
		if !Copy(h, i, efs, make([]string, 0), "internal/project/starters/term/.zed", filepath.Join(pnm, ".zed"), intr) {
			return
		}
	default:
		h.Failure(fmt.Sprintf("unknown project type %s", ty))
		return
	}
	if !files.IsFile(filepath.Join(pnm, "go.mod")) {
		if err := os.WriteFile(
			filepath.Join(pnm, "go.mod"),
			[]byte("module main\n\ngo 1.27"),
			os.ModePerm,
		); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	if !FixImports(h, pnm) {
		return
	}
	h.Success(fmt.Sprintf("project %s created with success!", pnm))
	switch ty {
	case WebProject:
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
		h.Tip(strings.Join([]string{
			"next steps",
			fmt.Sprintf("%s %s", st1, cm1),
			fmt.Sprintf("%s %s", st2, cm2),
			fmt.Sprintf("%s %s", st3, cm3),
			fmt.Sprintf("%s %s", st4, cm4),
		}, "\n"))
	default:
		st1 := fmt.Sprintf("1. cd %s", pnm)
		st2 := fmt.Sprintf("2. frizzante configure")
		st3 := fmt.Sprintf("3. frizzante dev")
		c1 := len(st1)
		c2 := len(st2)
		c3 := len(st3)
		w := max(c1, c2)
		p1 := strings.Repeat(" ", w-c1)
		p2 := strings.Repeat(" ", w-c2)
		p3 := strings.Repeat(" ", w-c3)
		cm1 := fmt.Sprintf("%s#changes directory to %s", p1, pnm)
		cm2 := fmt.Sprintf("%s#configures the project", p2)
		cm3 := fmt.Sprintf("%s#starts development mode", p3)
		h.Tip(strings.Join([]string{
			"next steps",
			fmt.Sprintf("%s %s", st1, cm1),
			fmt.Sprintf("%s %s", st2, cm2),
			fmt.Sprintf("%s %s", st3, cm3),
		}, "\n"))
	}
	ok = true
	return
}
