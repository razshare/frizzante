package animation

import "sync"

type Registration struct {
	Mutex  sync.Mutex
	Booked bool
	Frames []string
	Index  int
}
