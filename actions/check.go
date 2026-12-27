package actions

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func Check(
	c context.Context,
	h *history.Component,
	g, bun string, incr bool,
) (ok bool) {
	if !commands.Run(c, h, "", os.Environ(), g, "vet", "./...") {
		h.Failure("code check failed")
		return
	}
	if !commands.Run(c, h, "app", os.Environ(), bun, "x", "eslint") {
		h.Failure("code check failed")
		return
	}
	var d []byte
	var err error
	if d, err = os.ReadFile(filepath.Join("app", "package.json")); err != nil {
		return
	}
	type DevDependencies struct {
		SvelteCheck string `json:"svelte-check"`
	}
	type PackageJson struct {
		DevDependencies DevDependencies `json:"devDependencies"`
	}
	var pkg PackageJson
	if err = json.Unmarshal(d, &pkg); err != nil {
		return
	}
	var args []string
	if args = []string{"x", "svelte-check", "--tsconfig=./tsconfig.json"}; incr {
		args = append(args, "--incremental")
	}
	if pkg.DevDependencies.SvelteCheck != "" {
		if !commands.Run(c, h, "app", os.Environ(), bun, args...) {
			h.Failure("code check failed")
			return
		}
	}
	ok = true
	return
}
