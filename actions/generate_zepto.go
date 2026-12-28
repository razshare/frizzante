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

func GenerateZepto(
	c context.Context,
	h *history.Component, i *input.Component,
	bun string, efs embed.FS, intr bool,
) (ok bool) {
	var err error
	dir := filepath.Join("app", "lib", "styles", "zepto.css")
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
	if !Copy(h, i, efs, make([]string, 0), "internal/project/app/lib/styles/zepto.css", filepath.Join("app", "lib", "styles", "zepto.css"), intr) {
		return
	}
	if !NpmInstall(c, h, bun, "@mdi/js") {
		return
	}
	h.Tip(strings.Join([]string{
		"usage example",
		"<style>",
		"@import url(\"$lib/styles/zepto.css\");",
		"",
		".zepto {",
		"	--thm-bg: #FF5F00;",
		"	--thm-fg: #362b1f;",
		"	--dng-bg: #954a50;",
		"	--dng-fg: #edc1c1;",
		"	--scs-bg: #4b7a69;",
		"	--scs-fg: #d1eec5;",
		"}",
		"</style>",
		"and then in your markup",
		"<div class=\"zepto\">",
		"   <!-- content goes here -->",
		"</div>",
	}, "\n"))
	ok = true
	return
}
