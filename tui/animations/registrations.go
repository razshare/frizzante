package animations

import "github.com/razshare/frizzante/v2/stores"

var Registrations = stores.New(make([]stores.Store[*Animation], 0))
