package generations

import (
	"embed"

	"github.com/razshare/frizzante/v2/cli/tui/console"
)

type CopyOptions struct {
	Strict  bool
	Ignore  []string
	From    string
	To      string
	Efs     embed.FS
	Confirm console.Confirm
	Info    console.Info
	Success console.Success
}
