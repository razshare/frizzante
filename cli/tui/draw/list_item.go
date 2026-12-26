package draw

type ListItem struct {
	Id          string
	Render      func() string
	Highlighted bool
}
