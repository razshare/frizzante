package renders

type Render = func(opt Options) (htm string, err error)
