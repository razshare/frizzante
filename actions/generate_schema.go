package actions

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/input"
)

func GenerateSchema(
	c context.Context, h *history.Component, i *input.Component,
	sqlc, yml string, intr bool,
) (ok bool) {
	if yml == "" {
		if !intr {
			h.Failure("no sqlc.yaml file provided")
			return
		}
		var err error
		var nms []string
		if nms, err = files.FindWithSuffix(".", "sqlc.yaml"); err != nil {
			h.Failure(err.Error())
			return
		}
		opts := make([]input.Option, len(nms))
		for index, name := range nms {
			opts[index] = input.Option{Value: name, Label: name}
		}
		opts = append(opts, input.Option{Value: "other", Label: "other"})
		if yml = i.SingleChoice("where is your sqlc.yaml file located?", opts); yml == "other" {
			yml = i.Text("where is your sqlc.yaml file located?")
		}
	}
	if !files.IsFile(sqlc) {
		if !intr {
			h.Failure(fmt.Sprintf("%s is missing", sqlc))
			return
		}
		if !i.Confirm(fmt.Sprintf("%s is missing. Install?", sqlc)) {
			h.Failure("cannot continue generating schema because sqlc is missing")
			return
		}
		if !GenerateSqlc(h, sqlc) {
			return
		}
	}
	dir := filepath.Dir(yml)
	if !commands.Run(c, h, dir, os.Environ(), sqlc, "generate") {
		return
	}
	if !FixImports(h, dir) {
		return
	}
	h.Info(strings.Join([]string{
		"## usage example",
		"databases.Queries.FindTodosBySessionId(http.Request.Context(), \"session-id-123-...\")",
	}, "\n"))
	h.Success("schema generated")
	ok = true
	return
}
