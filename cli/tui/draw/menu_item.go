package draw

type MenuItem struct {
	Id          int
	RenderValue func() string
	Highlighted bool
}
