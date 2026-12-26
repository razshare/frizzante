package actions

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tags"
	"github.com/razshare/frizzante/v2/cli/tui/commands"
	"github.com/razshare/frizzante/v2/cli/tui/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func BuildMigrate(
	ctx context.Context,
	h *history.Component,
	ts, g, output string,
) (ok bool) {
	if !files.IsDirectory("migrate") {
		return
	}
	var err error
	var fileNames []string
	if fileNames, err = files.FindWithSuffix("migrate", ".go"); err != nil {
		h.Failure(err.Error())
		return
	}
	if len(fileNames) == 0 {
		return
	}
	buildOutput := filepath.Join(strings.ReplaceAll(output, "/", string(filepath.Separator)), "migrate")
	buildTags := make([]string, 0)
	if len(ts) > 0 {
		var parsedTags []string
		if parsedTags, err = tags.Parse(ts); err != nil {
			return
		}
		tagsLocal := make([]string, 0)
		for _, parsedTag := range parsedTags {
			tagsLocal = append(tagsLocal, parsedTag)
		}
		buildTags = append(buildTags, fmt.Sprintf("-tags=%s", strings.Join(tagsLocal, ",")))
	}
	buildMigrateArgs := []string{"build", fmt.Sprintf("-o=%s", buildOutput)}
	buildMigrateArgs = append(buildMigrateArgs, buildTags...)
	buildMigrateArgs = append(buildMigrateArgs, fmt.Sprintf(".%smigrate", string(filepath.Separator)))
	if !commands.Run(ctx, h, "", os.Environ(), g, buildMigrateArgs...) {
		h.Failure("something went wrong while building migrate")
		return
	}
	h.Success(fmt.Sprintf("project migrate built into %s", buildOutput))
	ok = true
	return
}
