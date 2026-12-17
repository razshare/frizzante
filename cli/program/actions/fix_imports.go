package actions

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func FixImports(failure console.Failure, directoryName string) (ok bool) {
	if !files.IsDirectory(directoryName) {
		failure(fmt.Sprintf("directory %s not found", directoryName))
		return
	}
	befores := [][]byte{
		[]byte("github.com/razshare/frizzante/v2/internal/project"),
	}
	after := []byte("main")
	var err error
	var entries []string
	if entries, err = files.ReadDirectory(directoryName); err != nil {
		failure(err.Error())
		return
	}
	for _, entry := range entries {
		if !strings.HasSuffix(entry, ".go") &&
			!strings.HasSuffix(entry, ".svelte") &&
			!strings.HasSuffix(entry, ".js") &&
			!strings.HasSuffix(entry, ".ts") {
			continue
		}
		var data []byte
		if data, err = os.ReadFile(entry); err != nil {
			failure(err.Error())
			return
		}
		for _, before := range befores {
			data = bytes.ReplaceAll(data, before, after)
		}
		if err = os.WriteFile(entry, data, os.ModePerm); err != nil {
			failure(err.Error())
			return
		}
	}
	ok = true
	return
}
