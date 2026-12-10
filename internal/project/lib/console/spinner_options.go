package console

type SpinnerOptions struct {
	Id        string
	Frames    []string
	Theme     Theme
	OnDrawEnd func()
	Messages  map[string]string
}
