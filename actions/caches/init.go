package caches

import (
	"fmt"
	"path/filepath"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func Init(
	h *history.Component,
	f, t string,
) (ok bool) {
	ext := filepath.Ext(f)
	if ext == ".zip" {
		if err := files.UnzipFile(f, t); err != nil {
			h.Failure(err.Error())
			return
		}
	} else {
		local := filepath.Join(t, filepath.Base(t)+ext)
		if err := files.CopyFile(f, local); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	h.Success(fmt.Sprintf("%s installed", t))
	ok = true
	return
}
