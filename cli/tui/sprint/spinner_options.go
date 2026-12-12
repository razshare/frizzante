package sprint

import "github.com/razshare/frizzante/v2/cli/tui/console"

type SpinnerOptions struct {
	Id        string
	Frames    []string
	Theme     console.Theme
	OnDrawEnd func()
	Messages  map[string]string
}
