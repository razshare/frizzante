package animations

import (
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
)

func Register(id string, rfr time.Duration, its ...string) {
	val, rls := Registrations.Acquire()
	defer rls()
	*val = append(*val, stores.New(&Animation{
		Id:      id,
		Frames:  its,
		Refresh: rfr,
		Index:   0,
		Booked:  false,
	}))
	return
}
