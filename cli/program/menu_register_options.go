package program

import (
	"embed"

	"github.com/razshare/frizzante/v2/internal/project/lib/console"
)

type MenuRegisterOptions struct {
	Args  []string
	Efs   embed.FS
	App   *console.App
	Event console.AppEvent
	Flags Flags
}
