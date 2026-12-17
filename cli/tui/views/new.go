package views

func New[T any](options ViewOptions[T]) *View[T] {
	previous := options.Previous
	previousStart := previous.Start
	previousEnd := previous.End
	position := options.Position
	height := options.Height
	items := previous.Items
	if len(items) > 0 {
		if position < previousStart {
			start := position
			end := start + height
			if countItems := len(items); end+1 > countItems {
				end = countItems
			}
			return &View[T]{
				Items: items,
				Start: start,
				End:   end,
			}
		}
		if position >= previousEnd {
			end := position + 1
			if countItems := len(items); end > countItems {
				end = countItems
			}
			var start int
			if start = end - height; start < 0 {
				start = 0
			}
			return &View[T]{
				Items: items,
				Start: start,
				End:   end,
			}
		}
	}
	start := previousStart
	end := previousEnd
	if countItems := len(items); end > countItems {
		end = countItems
	}
	return &View[T]{
		Items: items,
		Start: start,
		End:   end,
	}
}
