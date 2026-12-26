package main

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/routes/todos"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/types"
)

func main() {
	_ = types.Clear()
	_ = types.Generate[todos.Props]()
}
