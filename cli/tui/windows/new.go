package windows

func New[T any](prv Window[T], pos int, h int) *Window[T] {
	pst := prv.Start
	pend := prv.End
	items := prv.Items
	if len(items) > 0 {
		if pos < pst {
			st := pos
			end := st + h
			if c := len(items); end+1 > c {
				end = c
			}
			return &Window[T]{
				Items: items,
				Start: st,
				End:   end,
			}
		}
		if pos >= pend {
			end := pos + 1
			if countItems := len(items); end > countItems {
				end = countItems
			}
			var start int
			if start = end - h; start < 0 {
				start = 0
			}
			return &Window[T]{
				Items: items,
				Start: start,
				End:   end,
			}
		}
	}
	start := pst
	end := pend
	if countItems := len(items); end > countItems {
		end = countItems
	}
	return &Window[T]{
		Items: items,
		Start: start,
		End:   end,
	}
}
