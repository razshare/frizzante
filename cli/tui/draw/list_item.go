package draw

type ListItem struct {
	Id          string
	Draw        func() string
	Highlighted bool
}
