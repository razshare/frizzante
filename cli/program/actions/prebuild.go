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
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func Prebuild(
	ctx context.Context,
	failure console.Failure, info console.Info,
	tags, g string, args ...string,
) (ok bool) {
	if !files.IsDirectory("pre") {
		ok = true
		return
	}
	var err error
	var fileNames []string
	if fileNames, err = files.FindWithSuffix("pre", ".go"); err != nil {
		failure(err.Error())
		return
	}
	if len(fileNames) == 0 {
		return
	}
	preBuildArgs := []string{"run"}
	if len(tags) > 0 {
		var parsedTags []string
		if parsedTags, err = tags_.Parse(tags); err != nil {
			failure(err.Error())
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
	//if !messages.Command(messages.CommandOptions{
	//	Environment: os.Environ(),
	//	Program:     g,
	//	Args:        preBuildArgs,
	//}) {
	if !commands.Run(ctx, failure, info, "", os.Environ(), g, preBuildArgs...) {
		failure("something went wrong while running prebuild")
		return
	}
	ok = true
	return
}
