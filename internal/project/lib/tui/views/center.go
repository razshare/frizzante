package views

import "github.com/razshare/frizzante/v2/internal/project/lib/tui/stores"

func Center[T any](options CenterOptions[T]) View[T] {
	start := stores.Get[int](options.Id, "start")
	end := stores.Get[int](options.Id, "end")
	current := options.View.Current
	height := options.View.Height
	items := options.View.Items
	length := len(items)
	if current < *start {
		*start = current
	} else if current < *end {
		// Noop.
	} else if current >= height {
		*start = current - height + 1
		*start %= height
	}
	if *end = *start + height; *end > length {
		*end = length
	}
	return View[T]{
		Items:   items,
		Visible: items[*start:*end],
		Current: current,
		Height:  height,
		Start:   *start,
		End:     *end,
	}
}
