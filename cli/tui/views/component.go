package views

import (
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/lists"
)

func Component[T any](
	id string,
	position int,
	height int,
	list *lists.Async[T],
	onTopHintRender func() string,
	onItemRender func(count, index int, item T) string,
	onBottomHintRender func() string,
) components.Component {
	if onTopHintRender == nil {
		onTopHintRender = func() string {
			return ""
		}
	}
	if onItemRender == nil {
		onItemRender = func(count, index int, item T) string {
			return ""
		}
	}
	if onBottomHintRender == nil {
		onBottomHintRender = func() string {
			return ""
		}
	}
	return components.Component{
		Render: func(event events.Event) string {
			list.Mutex.Lock()
			defer list.Mutex.Unlock()
			previous, setPrevious := console.Store[View[T]]("view", id, "previous")
			defer func() { setPrevious(previous) }()
			if countItems := len(previous.Items); countItems == 0 {
				previous.Items = list.Items
				previous.Start = 0
				previous.End = height
			} else if listHasChanged := countItems != len(list.Items); listHasChanged {
				previous.Items = list.Items
			}
			view := New(ViewOptions[T]{
				Height:   height,
				Position: position,
				Previous: previous,
			})
			previous = *view
			length := len(list.Items)
			var builder strings.Builder
			if hasMoreAbove := view.Start > 0; hasMoreAbove {
				builder.WriteString(onTopHintRender())
			}
			window := view.Items[view.Start:view.End]
			relativeCount := view.Start + len(window)
			for index, item := range window {
				relativeIndex := view.Start + index
				builder.WriteString(onItemRender(relativeCount, relativeIndex, item))
			}
			if hasMoreBelow := view.End < length; hasMoreBelow {
				builder.WriteString(onBottomHintRender())
			}
			return builder.String()
		},
	}
}
