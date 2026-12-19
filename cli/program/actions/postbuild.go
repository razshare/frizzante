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

func Postbuild(
	ctx context.Context,
	failure console.Failure, info console.Info,
	tags, g string, args ...string,
) (ok bool) {
	if !files.IsDirectory("post") {
		return
	}
	var err error
	var fileNames []string
	if fileNames, err = files.FindWithSuffix("post", ".go"); err != nil {
		failure(err.Error())
		return
	}
	if len(fileNames) == 0 {
		return
	}
	postBuildArgs := []string{"run"}
	if len(tags) > 0 {
		var parsedTags []string
		if parsedTags, err = tags_.Parse(tags); err != nil {
			return
		}
		tagsLocal := make([]string, 0)
		for _, parsedTag := range parsedTags {
			tagsLocal = append(tagsLocal, parsedTag)
		}
		postBuildArgs = append(postBuildArgs, fmt.Sprintf("-tags=%s", strings.Join(tagsLocal, ",")))
	}
	postBuildArgs = append(postBuildArgs, fmt.Sprintf(".%spost", string(filepath.Separator)))
	postBuildArgs = append(postBuildArgs, args...)
	if !commands.Run(ctx, failure, info, "", os.Environ(), g, postBuildArgs...) {
		failure("something went wrong while running postbuild")
		return
	}
	ok = true
	return
}
