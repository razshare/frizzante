package draw

type ListOptions struct {
	Items            []ListItem
	RenderHeader     func() string
	RenderTopHint    func() string
	RenderBottomHint func() string
	RenderFooter     func() string
	RenderItem       func(it ListItem) string
}
