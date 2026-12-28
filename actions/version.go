package actions

import (
	"embed"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func Version(h *history.Component, efs embed.FS) (ok bool) {
	var d []byte
	var err error
	if d, err = efs.ReadFile("version.txt"); err != nil {
		h.Failure(err.Error())
		return
	}
	lns := strings.Split(string(d), "\n")
	if len(lns) == 0 {
		return
	}
	h.Info(lns[0])
	ok = true
	return
}
