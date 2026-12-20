package input

import "github.com/razshare/frizzante/v2/cli/tui/components"

type Component struct {
	components.Component
	Text    func(usr string) (val string)
	Confirm func(usr string) (val bool)
}
