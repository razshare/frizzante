package actions

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tags_ "github.com/razshare/frizzante/v2/cli/tags"
	"github.com/razshare/frizzante/v2/cli/tui/commands"
	"github.com/razshare/frizzante/v2/cli/tui/console"
)

func Build(
	ctx context.Context,
	failure console.Failure, info console.Info, success console.Success,
	tags, g, bun, output string, args ...string,
) (ok bool) {
	if !Prebuild(ctx, failure, info, tags, g, args...) {
		return
	}
	if !Package(failure, info, success, bun) {
		return
	}
	buildOutput := filepath.Join(strings.ReplaceAll(output, "/", string(filepath.Separator)), "start")
	buildTags := make([]string, 0)
	if len(tags) > 0 {
		var err error
		var parsedTags []string
		if parsedTags, err = tags_.Parse(tags); err != nil {
			failure(err.Error())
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
	if !commands.Run(ctx, failure, info, "", os.Environ(), g, buildArgs...) {
		failure("something went wrong while building start\"")
		return
	}
	success(fmt.Sprintf("start binary built into %s", buildOutput))
	if !BuildMigrate(ctx, failure, info, success, tags, g, output) {
		return
	}
	if !Postbuild(ctx, failure, info, tags, g, args...) {
		return
	}
	ok = true
	return
}
