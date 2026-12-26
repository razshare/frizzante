package caches

import (
	"path/filepath"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/security"
	"github.com/razshare/frizzante/v2/paths"
)

func CreateFileName(val string) (fn string, err error) {
	var cache string
	if cache, err = paths.Cache(); err != nil {
		return
	}
	hash := security.Sha1(val)
	ext := filepath.Ext(val)
	if ext != ".exe" && ext != ".zip" {
		ext = ""
	}
	fn = filepath.Join(cache, hash+ext)
	return
}
