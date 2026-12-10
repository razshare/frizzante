package console

type InputOptions struct {
	Id            string
	Theme         Theme
	Event         AppEvent
	OnTitleRender func(title string) string
	OnValueRender func(value string) string
	OnActivate    func(value string)
	OnDeactivate  func()
}
