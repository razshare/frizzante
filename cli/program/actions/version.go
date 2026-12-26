package actions

import (
	"embed"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/history"
)

func Version(hst *history.Component, efs embed.FS) (ok bool) {
	var err error
	var data []byte
	if data, err = efs.ReadFile("version"); err != nil {
		hst.Failure(err.Error())
		return
	}
	version := string(data)
	lines := strings.Split(version, "\n")
	if len(lines) == 0 {
		return
	}
	hst.Info(lines[0])
	ok = true
	return
}
