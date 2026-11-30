package console

import (
	"fmt"
	"image/color"
)

type MenuOptions struct {
	Event     Event
	Color     color.RGBA
	Indicator string
	Items     []string
	Active    *int
}

func Menu(options MenuOptions) {
	size := len(options.Items)
	if IsKey(IsKeyOptions{Event: options.Event, Key: KeyArrowDown}) {
		*options.Active++
		*options.Active %= size
	}
	if IsKey(IsKeyOptions{Event: options.Event, Key: KeyArrowUp}) {
		if *options.Active <= 0 {
			*options.Active = size
		} else {
			*options.Active--
		}
	}
	for index, item := range options.Items {
		if index == *options.Active {
			Write(WriteOptions{
				Event: options.Event,
				Color: options.Color,
				Text: fmt.Sprintf(
					"%s %d. %s\r\n",
					options.Indicator, index, item,
				),
			})
			continue
		}
		Write(WriteOptions{
			Event: options.Event,
			Text:  fmt.Sprintf("%d. %s\r\n", index, item),
		})
	}
}
