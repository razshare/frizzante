package console

import "image/color"

type WriteOptions struct {
	Event Event
	Color color.RGBA
	Text  string
}

func Write(options WriteOptions) {
	var counter int
	counter += int(options.Color.R)
	counter += int(options.Color.G)
	counter += int(options.Color.B)
	counter += int(options.Color.A)
	if counter == 0 {
		options.Event.App.Builder.WriteString(options.Text)
		return
	}
	options.Event.App.Builder.WriteString("\033[0m")
	options.Event.App.Builder.WriteString(Foreground(options.Color))
	options.Event.App.Builder.WriteString(options.Text)
	options.Event.App.Builder.WriteString("\033[0m")
}
