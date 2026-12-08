package views

func Align[T any](options AlignOptions[T]) View[T] {
	var start int
	var end int
	current := options.Current
	height := options.Height
	items := options.Items
	if current < height {
		end = height
	} else {
		end = current + 1
	}
	start = end - height
	visibleItems := items[start:end]
	invisiblePrefix := items[:start]
	invisibleSuffix := items[end:]
	return View[T]{
		AllItems:              items,
		VisibleItems:          visibleItems,
		InvisiblePrefix:       invisiblePrefix,
		InvisibleSuffix:       invisibleSuffix,
		Height:                len(visibleItems),
		InvisiblePrefixHeight: len(invisiblePrefix),
		InvisibleSuffixHeight: len(invisibleSuffix),
		CurrentPosition:       current,
		StartPosition:         start,
		EndPosition:           end,
	}
}
