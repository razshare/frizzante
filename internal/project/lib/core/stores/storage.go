package stores

import "github.com/razshare/frizzante/v2/internal/project/lib/core/maps"

var Storage = maps.NewAsync[string, any]()
