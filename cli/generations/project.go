package generations

import (
	"os"
	"path/filepath"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func Project(options ProjectOptions) (err error) {
	if err = Copy(CopyOptions{
		From:    "internal/project",
		To:      options.Name,
		Efs:     options.Efs,
		Confirm: options.Confirm,
		Info:    options.Info,
		Success: options.Success,
		Ignore: []string{
			"internal/project/LICENSE",
		},
	}); err != nil {
		return
	}
	if !files.IsFile(filepath.Join(options.Name, "go.mod")) {
		if err = os.WriteFile(
			filepath.Join(options.Name, "go.mod"),
			[]byte("module main\n\ngo 1.27"),
			os.ModePerm,
		); err != nil {
			return
		}
	}
	err = FixImports(FixImportsOptions{Directory: options.Name})
	return
}
