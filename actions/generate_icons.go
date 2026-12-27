package actions

import (
	"context"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/input"
)

func GenerateIcons(
	c context.Context,
	h *history.Component, i *input.Component,
	bun string, efs embed.FS, intr bool,
) (ok bool) {
	var err error
	dir := filepath.Join("app", "lib", "components", "icons")
	if files.IsDirectory(dir) {
		if !intr {
			h.Failure(fmt.Sprintf("%s already exists", dir))
			return
		}
		if i.Confirm(fmt.Sprintf("%s already exists. Remove?", dir)) {
			if err = os.RemoveAll(dir); err != nil {
				h.Failure(err.Error())
				return
			}
		}
	}
	if !Copy(h, i, efs, make([]string, 0), "internal/project/app/lib/components/icons", filepath.Join("app", "lib", "components", "icons"), intr) {
		return
	}
	if !NpmInstall(c, h, bun, "@mdi/js") {
		return
	}
	h.Tip(strings.Join([]string{
		"usage example",
		"<script lang=\"ts\">",
		"    import Icon from '$lib/components/icons/Icon.svelte'",
		"    import { mdiClose } from '@mdi/js'",
		"</script>",
		"",
		"<Icon path={mdiClose}/>",
	}, "\n"))
	ok = true
	return
}
