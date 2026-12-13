package histories

import "github.com/razshare/frizzante/v2/internal/project/lib/core/lists"

type History struct {
	lists.Async[string]
	Width int
}
