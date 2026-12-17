package actions

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func GenerateProject(
	failure console.Failure, info console.Info, success console.Success, tip console.Tip, confirm console.Confirm,
	efs embed.FS, ignore []string, projectName string,
) (ok bool) {
	if !Copy(failure, info, success, confirm, efs, ignore, "internal/project", projectName) {
		return
	}
	if !files.IsFile(filepath.Join(projectName, "go.mod")) {
		if err := os.WriteFile(
			filepath.Join(projectName, "go.mod"),
			[]byte("module main\n\ngo 1.27"),
			os.ModePerm,
		); err != nil {
			failure(err.Error())
			return
		}
	}
	if !FixImports(failure, projectName) {
		return
	}

	success(fmt.Sprintf("project %s created with success!", projectName))
	step1 := fmt.Sprintf("1. cd %s", projectName)
	step2 := fmt.Sprintf("2. frizzante configure")
	step3 := fmt.Sprintf("3. frizzante migrate")
	step4 := fmt.Sprintf("4. frizzante dev")
	length1 := len(step1)
	length2 := len(step2)
	length3 := len(step3)
	length4 := len(step4)
	width := max(length1, length2)
	padding1 := strings.Repeat(" ", width-length1)
	padding2 := strings.Repeat(" ", width-length2)
	padding3 := strings.Repeat(" ", width-length3)
	padding4 := strings.Repeat(" ", width-length4)
	comment1 := fmt.Sprintf("%s#changes directory to %s", padding1, projectName)
	comment2 := fmt.Sprintf("%s#configures the project", padding2)
	comment3 := fmt.Sprintf("%s#migrates local database", padding3)
	comment4 := fmt.Sprintf("%s#starts development mode", padding4)
	tip(strings.Join([]string{
		"## next steps",
		fmt.Sprintf("%s %s", step1, comment1),
		fmt.Sprintf("%s %s", step2, comment2),
		fmt.Sprintf("%s %s", step3, comment3),
		fmt.Sprintf("%s %s", step4, comment4),
	}, "\n"))
	ok = true
	return
}
