package console

import "github.com/razshare/frizzante/v2/internal/project/lib/tui/text"

func Append(options AppendOptions) {
	var counter int
	counter += int(options.Color.R)
	counter += int(options.Color.G)
	counter += int(options.Color.B)
	counter += int(options.Color.A)
	if counter == 0 {
		Builder.WriteString(options.Text)
		return
	}
	Builder.WriteString(text.WithForeground(options.Color, options.Text))
}
