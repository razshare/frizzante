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

func Prebuild(
	ctx context.Context,
	h *history.Component,
	ts, g string,
	args ...string,
) (ok bool) {
	if !files.IsDirectory("pre") {
		ok = true
		return
	}
	var err error
	var fileNames []string
	if fileNames, err = files.FindWithSuffix("pre", ".go"); err != nil {
		h.Failure(err.Error())
		return
	}
	if len(fileNames) == 0 {
		return
	}
	preBuildArgs := []string{"run"}
	if len(ts) > 0 {
		var parsedTags []string
		if parsedTags, err = tags.Parse(ts); err != nil {
			h.Failure(err.Error())
			return
		}
		tagsLocal := make([]string, 0)
		for _, parsedTag := range parsedTags {
			tagsLocal = append(tagsLocal, parsedTag)
		}
		preBuildArgs = append(preBuildArgs, fmt.Sprintf("-tags=%s", strings.Join(tagsLocal, ",")))
	}
	preBuildArgs = append(preBuildArgs, fmt.Sprintf(".%spre", string(filepath.Separator)))
	preBuildArgs = append(preBuildArgs, args...)
	if !commands.Run(ctx, h, "", os.Environ(), g, preBuildArgs...) {
		h.Failure("something went wrong while running prebuild")
		return
	}
	ok = true
	return
}
