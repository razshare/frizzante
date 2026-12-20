package actions

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tags_ "github.com/razshare/frizzante/v2/cli/tags"
	"github.com/razshare/frizzante/v2/cli/tui/commands"
	"github.com/razshare/frizzante/v2/cli/tui/history"
)

func Build(
	ctx context.Context,
	h *history.Component,
	tags, g, bun, output string, args ...string,
) (ok bool) {
	if !Prebuild(ctx, h, tags, g, args...) {
		return
	}
	if !Package(h, bun) {
		return
	}
	buildOutput := filepath.Join(strings.ReplaceAll(output, "/", string(filepath.Separator)), "start")
	buildTags := make([]string, 0)
	if len(tags) > 0 {
		var err error
		var parsedTags []string
		if parsedTags, err = tags_.Parse(tags); err != nil {
			h.Failure(err.Error())
			return
		}
		tagsLocal := make([]string, 0)
		for _, parsedTag := range parsedTags {
			tagsLocal = append(tagsLocal, parsedTag)
		}
		buildTags = append(buildTags, fmt.Sprintf("-tags=%s", strings.Join(tagsLocal, ",")))
	}
	buildArgs := []string{"build", fmt.Sprintf("-o=%s", buildOutput)}
	buildArgs = append(buildArgs, buildTags...)
	buildArgs = append(buildArgs, ".")
	if !commands.Run(ctx, h, "", os.Environ(), g, buildArgs...) {
		h.Failure("something went wrong while building start\"")
		return
	}
	h.Success(fmt.Sprintf("start binary built into %s", buildOutput))
	if !BuildMigrate(ctx, h, tags, g, output) {
		return
	}
	if !Postbuild(ctx, h, tags, g, args...) {
		return
	}
	ok = true
	return
}
