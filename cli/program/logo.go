package program

import "github.com/razshare/frizzante/v2/internal/project/lib/console"

func Logo(options LogoOptions) string {
	return console.Box(console.BoxOptions{
		Value:      options.Value,
		BorderType: console.BoxTypeSecondary,
		ValueType:  console.BoxTypePrimary,
		Theme:      options.Theme,
	})
}
