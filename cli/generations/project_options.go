package generations

import (
	"embed"

	"github.com/razshare/frizzante/v2/cli/tui/console"
)

type ProjectOptions struct {
	Interactive bool
	Name        string
	Efs         embed.FS
	Confirm     console.Confirm
	Info        console.Info
	Success     console.Success
	Failure     console.Failure
}
