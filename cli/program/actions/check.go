package actions

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/razshare/frizzante/v2/cli/tui/commands"
	"github.com/razshare/frizzante/v2/cli/tui/history"
	"github.com/razshare/frizzante/v2/tui/spinners"
)

func Check(
	ctx context.Context,
	hst *history.Component,
	g, bun string, incr bool,
) (ok bool) {
	spin := spinners.New("checking code")
	go spinners.Start(spin)
	defer spinners.Stop(spin)
	if !commands.Run(ctx, hst, "", os.Environ(), g, "vet", "./...") {
		hst.Failure("code check failed")
		return
	}
	if !commands.Run(ctx, hst, "app", os.Environ(), bun, "x", "eslint") {
		hst.Failure("code check failed")
		return
	}
	var err error
	var data []byte
	if data, err = os.ReadFile(filepath.Join("app", "package.json")); err != nil {
		return
	}
	type DevDependencies struct {
		SvelteCheck string `json:"svelte-check"`
	}
	type PackageJson struct {
		DevDependencies DevDependencies `json:"devDependencies"`
	}
	var pkg PackageJson
	if err = json.Unmarshal(data, &pkg); err != nil {
		return
	}
	var args []string
	if args = []string{"x", "svelte-check", "--tsconfig=./tsconfig.json"}; incr {
		args = append(args, "--incremental")
	}
	if pkg.DevDependencies.SvelteCheck != "" {
		if !commands.Run(ctx, hst, "app", os.Environ(), bun, args...) {
			hst.Failure("code check failed")
			return
		}
	}
	ok = true
	return
}
