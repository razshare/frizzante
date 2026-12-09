package program

import "github.com/razshare/frizzante/v2/internal/project/lib/tui/boxes"

func Logo(options LogoOptions) string {
	return boxes.New(boxes.Options{
		Value:      options.Value,
		BorderType: boxes.TypeSecondary,
		ValueType:  boxes.TypePrimary,
		Theme:      options.Theme,
	})
}
