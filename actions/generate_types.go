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
	"github.com/razshare/frizzante/v2/tags"
)

func GenerateType(
	c context.Context, h *history.Component,
	g, ts string, args ...string,
) (ok bool) {
	if !files.IsDirectory("types") {
		ok = true
		return
	}
	var err error
	var fs []string
	if fs, err = files.ReadDirectoryRecursively("types"); err != nil {
		return
	}
	for _, f := range fs {
		if strings.HasSuffix(f, ".go") {
			targs := []string{"run"}
			if len(ts) > 0 {
				var pts []string
				if pts, err = tags.Parse(ts); err != nil {
					return
				}
				tsl := make([]string, 0)
				for _, pt := range pts {
					tsl = append(tsl, pt)
				}
				targs = append(targs, fmt.Sprintf("-tags=%s", strings.Join(tsl, ",")))
			}
			targs = append(targs, fmt.Sprintf(".%stypes", string(filepath.Separator)))
			targs = append(targs, args...)
			if !commands.Run(c, h, "", os.Environ(), g, targs...) {
				return
			}
			h.Info(strings.Join([]string{
				"usage example",
				"<script lang=\"ts\">",
				"    import type { Props } from \"$gen/types/main/lib/routes/todos/props\"",
				"    let { items }: Props = $props()",
				"</script>",
			}, "\n"))
			h.Success("types generated")
			break
		}
	}
	ok = true
	return
}
