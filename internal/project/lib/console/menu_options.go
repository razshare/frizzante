package console

type MenuOptions struct {
	Id                 string
	Items              []MenuItem
	Theme              Theme
	Event              AppEvent
	OnTitleRender      func(id string) string
	OnTopHintRender    func() string
	OnBottomHintRender func() string
	OnItemRender       func(item MenuItem) string
	OnActivate         func(item MenuItem)
	OnDeactivate       func()
	Height             int
}
