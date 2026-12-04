package menus

type Item struct {
	Id          int
	Value       string
	Highlighted bool
	Active      bool
	OnActive    func()
}
