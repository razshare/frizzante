package windows

func New[T any](its []T, pos int, h int) *Window[T] {
	count := len(its)
	if pos >= h {
		delta := pos - h + 1
		start := delta % count
		end := (h + delta) % (count + 1)
		return &Window[T]{
			Items: its,
			Start: start,
			End:   end,
		}
	}
	return &Window[T]{
		Items: its,
		End:   h % (count + 1),
	}
}
