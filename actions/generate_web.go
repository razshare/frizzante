package actions

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/input"
)

func GenerateWeb(
	h *history.Component, i *input.Component,
	efs embed.FS, intr bool,
) (ok bool) {
	var err error
	dir := filepath.Join("lib", "web")
	if files.IsDirectory(dir) {
		if !intr {
			h.Failure(fmt.Sprintf("%s already exists", dir))
			return
		}
		if !i.Confirm(fmt.Sprintf("%s already exists. Remove?", dir)) {
			h.Failure("cannot continue generating web package because it already exists")
			return
		}
		if err = os.RemoveAll(dir); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	dir = filepath.Join("app", "lib", "scripts", "web")
	if files.IsDirectory(dir) {
		if !intr {
			err = fmt.Errorf("%s already exists", dir)
			return
		}
		if i.Confirm(fmt.Sprintf("%s already exists. Remove?", dir)) {
			if err = os.RemoveAll(dir); err != nil {
				h.Failure(err.Error())
				return
			}
		}
	}
	dir = filepath.Join("app", "lib", "components", "web")
	if files.IsDirectory(dir) {
		if !intr {
			err = fmt.Errorf("%s already exists", dir)
			return
		}
		if i.Confirm(fmt.Sprintf("%s already exists. Remove?", dir)) {
			if err = os.RemoveAll(dir); err != nil {
				h.Failure(err.Error())
				return
			}
		}
	}
	dir = filepath.Join("app", "lib", "types", "web")
	if files.IsDirectory(dir) {
		if !intr {
			err = fmt.Errorf("%s already exists", dir)
			return
		}
		if i.Confirm(fmt.Sprintf("%s already exists. Remove?", dir)) {
			if err = os.RemoveAll(dir); err != nil {
				h.Failure(err.Error())
				return
			}
		}
	}
	if !Copy(h, i, efs, make([]string, 0), "internal/project/lib/web", filepath.Join("lib", "web"), intr) {
		return
	}
	if !Copy(h, i, efs, make([]string, 0), "internal/project/app/lib/scripts/web", filepath.Join("app", "lib", "scripts", "web"), intr) {
		return
	}
	if !Copy(h, i, efs, make([]string, 0), "internal/project/app/lib/components/web", filepath.Join("app", "lib", "components", "web"), intr) {
		return
	}
	if !Copy(h, i, efs, make([]string, 0), "internal/project/app/lib/types/web", filepath.Join("app", "lib", "types", "web"), intr) {
		return
	}
	if !FixImports(h, filepath.Join("lib", "web")) {
		return
	}
	ok = true
	return
}
