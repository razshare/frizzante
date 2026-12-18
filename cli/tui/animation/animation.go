package animation

import "sync"

type Animation struct {
	Id     string
	Mutex  sync.Mutex
	Booked bool
	Frame  string
}
