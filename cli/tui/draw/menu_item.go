package draw

type MenuItem struct {
	Id          string
	Draw        func() string
	OnActivate  func(args []string)
	Highlighted bool
}
