package views

func New[T any](options ViewOptions[T]) *View[T] {
	var start int
	var end int
	height := options.Height
	items := options.Items
	if options.Current < height {
		end = min(height, len(items))
	} else {
		end = options.Current + 1
	}
	if start = end - height; start < 0 {
		start = 0
	}
	visibleItems := items[start:end]
	invisiblePrefix := items[:start]
	invisibleSuffix := items[end:]
	return &View[T]{
		ItemsAll:      items,
		ItemsVisible:  visibleItems,
		ItemsPrefix:   invisiblePrefix,
		ItemsSuffix:   invisibleSuffix,
		PositionStart: start,
		PositionEnd:   end,
	}
}
