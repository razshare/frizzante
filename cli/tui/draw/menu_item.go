package draw

type MenuItem struct {
	Id          string
	Draw        func() string
	Highlighted bool
}
