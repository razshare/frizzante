package sprint

import (
	"fmt"
	colors "image/color"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/animation"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/cli/tui/views"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/lists"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
)

func History(options HistoryOptions) string {
	if len(options.Items) == 0 {
		return ""
	}
	if options.OnDeactivate == nil {
		options.OnDeactivate = func() {
			// Noop.
		}
	}
	id := options.Title
	event := options.Event
	theme := options.Theme
	height := options.Height
	disabled := options.Disabled
	dispatcher := options.Dispatcher
	type Item struct {
		Height int
		Lines  []string
	}
	type ItemLine struct {
		Item  *Item
		Value string
	}
	var items []Item
	var itemsLines []ItemLine
	for _, section := range options.Items {
		if trimmed := strings.TrimSpace(Printable(section)); trimmed == "" {
			continue
		}
		var item Item
		for line := range strings.SplitSeq(section, "\n") {
			item.Height++
			itemLine := ItemLine{Item: &item, Value: line}
			item.Lines = append(item.Lines, line)
			itemsLines = append(itemsLines, itemLine)
		}
		items = append(items, item)
	}
	countItemsLines := len(itemsLines)
	current, setCurrent := stores.Value[int]("history/current")
	if !disabled {
		switch true {
		case events.Is(event, keys.Escape),
			events.Is(event, keys.Enter):
			go options.OnDeactivate()

		case events.Is(event, keys.ArrowDown...):
			setCurrent((current() + 1) % countItemsLines)
		case events.Is(event, keys.ArrowUp...):
			if setCurrent(current() - 1); current() < 0 {
				setCurrent(countItemsLines - 1)
			}
		}
	} else {
		setCurrent(countItemsLines - 1)
	}
	var builder strings.Builder
	builder.WriteString(Color(theme.Info))
	builder.WriteString(Bold)
	builder.WriteString(fmt.Sprintf("┌⏱ %s\n", id))
	builder.WriteString(Bleach)
	builder.WriteString(Color(theme.Info))
	var content strings.Builder
	view := views.Component(
		options.Title,
		current(), height,
		&lists.Async[ItemLine]{Items: itemsLines},
		func() string {
			return fmt.Sprintf(
				"%s│ %s↑ more above%s\n",
				Color(theme.Info),
				Color(theme.Hint),
				Bleach,
			)
		},
		func(count, index int, line ItemLine) string {
			content.Reset()
			var indicator string
			if isLineHighlighted := current() == index; isLineHighlighted {
				var color colors.RGBA
				if disabled {
					color = theme.Hint
				} else {
					color = theme.Info
				}
				var pointer string
				if disabled {
					pointer = "▶"
				} else {
					pointer = animation.Get("pointer")
					_ = dispatcher
					//go func() {
					//	time.Sleep(time.Second)
					//	events.Tick(dispatcher)
					//}()
				}
				indicator = fmt.Sprintf(
					"%s%s%s",
					Color(color), pointer, Bleach,
				)
			} else {
				indicator = " "
			}
			content.WriteString(fmt.Sprintf(
				"%s│%s%s%s%s\n",
				Color(theme.Info), indicator, Bleach, line.Value, Bleach,
			))
			return content.String()
		},
		func() string {
			return fmt.Sprintf(
				"%s│ %s↓ more below%s\n",
				Color(theme.Info),
				Color(theme.Hint),
				Bleach,
			)
		},
	)
	builder.WriteString(view.Render(event))
	builder.WriteString(fmt.Sprintf(
		"%s⩩ %s↑ up • ↓ down • enter back • esc back%s\n",
		Color(theme.Info),
		Color(theme.Hint), Bleach,
	))
	return Fill(theme, strings.TrimSpace(builder.String()), ".")
}
