package console

func ViewAlign[T any](options ViewAlignOptions[T]) View[T] {
	var start int
	var end int
	current := options.Current
	height := options.Height
	items := options.Items
	if current < height {
		end = min(height, len(items))
	} else {
		end = current + 1
	}
	if start = end - height; start < 0 {
		start = 0
	}
	visibleItems := items[start:end]
	invisiblePrefix := items[:start]
	invisibleSuffix := items[end:]
	return View[T]{
		ItemsAll:        items,
		ItemsVisible:    visibleItems,
		ItemsPrefix:     invisiblePrefix,
		ItemsSuffix:     invisibleSuffix,
		PositionCurrent: current,
		PositionStart:   start,
		PositionEnd:     end,
	}
}
