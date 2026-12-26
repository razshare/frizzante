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

func GenerateType(
	ctx context.Context, hst *history.Component,
	g, ts string, args ...string,
) (ok bool) {
	if !files.IsDirectory("types") {
		ok = true
		return
	}
	var err error
	var fileNames []string
	if fileNames, err = files.ReadDirectory("types"); err != nil {
		return
	}
	for _, fileName := range fileNames {
		if strings.HasSuffix(fileName, ".go") {
			targs := []string{"run"}
			if len(ts) > 0 {
				var parsedTags []string
				if parsedTags, err = tags.Parse(ts); err != nil {
					return
				}
				tagsLocal := make([]string, 0)
				for _, parsedTag := range parsedTags {
					tagsLocal = append(tagsLocal, parsedTag)
				}
				targs = append(targs, fmt.Sprintf("-tags=%s", strings.Join(tagsLocal, ",")))
			}
			targs = append(targs, fmt.Sprintf(".%stypes", string(filepath.Separator)))
			targs = append(targs, args...)
			if !commands.Run(ctx, hst, "", os.Environ(), g, targs...) {
				return
			}
			hst.Success("types generated")
			hst.Tip(strings.Join([]string{
				"## usage example",
				"<script lang=\"ts\">",
				"    import type { Props } from \"$gen/types/main/lib/routes/todos/props\"",
				"    let { items }: Props = $props()",
				"</script>",
			}, "\n"))
			break
		}
	}
	ok = true
	return
}
