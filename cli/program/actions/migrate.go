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

func Migrate(
	ctx context.Context,
	h *history.Component,
	ts, g string, args ...string,
) (ok bool) {
	if !files.IsDirectory("migrate") {
		return
	}
	var err error
	var fileNames []string
	if fileNames, err = files.ReadDirectory("migrate"); err != nil {
		h.Failure(err.Error())
		return
	}
	for _, fileName := range fileNames {
		if strings.HasSuffix(fileName, ".go") {
			migrateArgs := []string{"run"}
			if len(ts) > 0 {
				var parsedTags []string
				if parsedTags, err = tags.Parse(ts); err != nil {
					return
				}
				tagsLocal := make([]string, 0)
				for _, parsedTag := range parsedTags {
					tagsLocal = append(tagsLocal, parsedTag)
				}
				migrateArgs = append(migrateArgs, fmt.Sprintf("-tags=%s", strings.Join(tagsLocal, ",")))
			}
			migrateArgs = append(migrateArgs, fmt.Sprintf(".%smigrate", string(filepath.Separator)))
			migrateArgs = append(migrateArgs, args...)
			if !commands.Run(ctx, h, "", os.Environ(), g, migrateArgs...) {
				h.Failure("something went wrong while running migrations")
				return
			}
			h.Success("database migrated")
			break
		}
	}
	ok = true
	return
}
