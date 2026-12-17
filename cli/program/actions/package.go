package actions

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/razshare/frizzante/v2/cli/tui/commands"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/esbuild"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func Package(
	failure console.Failure, info console.Info, success console.Success,
	bun string,
) (ok bool) {
	if !commands.Run(context.Background(), failure, info, "app", os.Environ(), bun, "x", "vite", "build", "--logLevel=info", "--outDir=dist/client", "--emptyOutDir=true") {
		failure("could not package ./app client")
		return
	}
	if !commands.Run(context.Background(), failure, info, "app", os.Environ(), bun, "x", "vite", "build", "--logLevel=info", "--outDir=dist/server", "--emptyOutDir=true", "--ssr=app.server.ts") {
		failure("could not package ./app server")
		return
	}
	var err error
	var data []byte
	if data, err = os.ReadFile(filepath.Join("app", "dist", "server", "app.server.js")); err != nil {
		failure(err.Error())
		return
	}
	source := strings.Replace(string(data), `await obfuscated_import(`, "await import(", 1)
	emptyTsFileName := fmt.Sprintf(".%s%s", string(os.PathSeparator), filepath.Join(".gen", "empty.ts"))
	if !files.IsFile(emptyTsFileName) {
		if err = os.WriteFile(emptyTsFileName, []byte("export default {}"), os.ModePerm); err != nil {
			return
		}
	}
	var sourceStringBundled string
	if sourceStringBundled, err = esbuild.Bundle("app", api.FormatCommonJS, source, map[string]string{
		"node:crypto":      strings.ReplaceAll(emptyTsFileName, string(os.PathSeparator), "/"),
		"node:async_hooks": strings.ReplaceAll(emptyTsFileName, string(os.PathSeparator), "/"),
	}); err != nil {
		failure(err.Error())
		return
	}
	if err = os.RemoveAll(emptyTsFileName); err != nil {
		failure(err.Error())
		return
	}
	if err = os.RemoveAll(filepath.Join("app", "dist", "server", "app.server.js")); err != nil {
		failure(err.Error())
		return
	}
	if err = os.WriteFile(filepath.Join("app", "dist", "server", "app.server.js"), []byte(sourceStringBundled), os.ModePerm); err != nil {
		failure(err.Error())
		return
	}
	success(fmt.Sprintf("project app packaged into %s", filepath.Join("app", "dist")))
	ok = true
	return
}
