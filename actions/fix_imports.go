package actions

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func FixImports(h *history.Component, dir string) (ok bool) {
	if !files.IsDirectory(dir) {
		h.Failure(fmt.Sprintf("directory %s not found", dir))
		return
	}
	bfrs := [][]byte{
		[]byte("github.com/razshare/frizzante/v2/internal/project"),
	}
	afts := []byte("main")
	var err error
	var its []string
	if its, err = files.ReadDirectoryRecursively(dir); err != nil {
		h.Failure(err.Error())
		return
	}
	for _, it := range its {
		if !strings.HasSuffix(it, ".go") &&
			!strings.HasSuffix(it, ".svelte") &&
			!strings.HasSuffix(it, ".js") &&
			!strings.HasSuffix(it, ".ts") {
			continue
		}
		var d []byte
		if d, err = os.ReadFile(it); err != nil {
			h.Failure(err.Error())
			return
		}
		for _, bf := range bfrs {
			d = bytes.ReplaceAll(d, bf, afts)
		}
		if err = os.WriteFile(it, d, os.ModePerm); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	ok = true
	return
}
