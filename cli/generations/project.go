package generations

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func Project(options ProjectOptions) (err error) {
	if err = Copy(CopyOptions{
		From: "internal/project",
		To:   options.Name,
		Efs:  options.Efs,
		Ignore: []string{
			"internal/project/LICENSE",
			"internal/project/lib/console",
		},
	}); err != nil {
		return
	}
	if !files.IsFile(filepath.Join(options.Name, "go.mod")) {
		if err = os.WriteFile(
			filepath.Join(options.Name, "go.mod"),
			[]byte("module main\n\ngo 1.26.4"),
			os.ModePerm,
		); err != nil {
			return
		}
	}
	err = FixImports(FixImportsOptions{Directory: options.Name})
	airFileName := filepath.Join(options.Name, ".air.toml")
	if files.IsFile(airFileName) {
		var data []byte
		if data, err = os.ReadFile(airFileName); err != nil {
			return
		}
		normalizedAirConfig := strings.ReplaceAll(string(data), "/", string(os.PathSeparator))
		if err = os.WriteFile(airFileName, []byte(normalizedAirConfig), os.ModePerm); err != nil {
			return
		}
	}
	return
}
