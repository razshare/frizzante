package views

import (
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/lists"
)

func Component[T any](
	current int,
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
			view := New(ViewOptions[T]{
				Height:  height,
				Items:   list.Items,
				Current: current,
			})
			length := len(list.Items)
			var builder strings.Builder
			if hasMoreAbove := view.PositionStart > 0; hasMoreAbove {
				builder.WriteString(onTopHintRender())
			}
			relativeCount := view.PositionStart + len(view.ItemsVisible)
			for index, item := range view.ItemsVisible {
				relativeIndex := view.PositionStart + index
				builder.WriteString(onItemRender(relativeCount, relativeIndex, item))
			}
			if hasMoreBelow := view.PositionEnd < length; hasMoreBelow {
				builder.WriteString(onBottomHintRender())
			}
			return builder.String()
		},
	}
}
