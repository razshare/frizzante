package input

import "github.com/razshare/frizzante/v2/internal/project/lib/term/components"

type Component struct {
	components.Component
	Text                    func(msg string) (val string)
	TextWithPrefixAndSuffix func(msg string, pfx string, sfx string) (val string)
	TextWithPrefix          func(msg string, pfx string) (val string)
	TextWithSuffix          func(msg string, sfx string) (val string)
	Confirm                 func(msg string) (val bool)
	SingleChoice            func(msg string, opts []Option) (val string)
	MultipleChoice          func(msg string, opts []Option) (vals []string)
}
