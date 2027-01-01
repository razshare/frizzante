package views

func NewData(v View) Data {
	return Data{
		Name:   v.Name,
		Render: v.RenderMode,
		Align:  v.AlignMode,
		Props:  v.Props,
	}
}
