package console

import "os"

type RunOptions struct {
	Events   chan Event
	ErrorLog *os.File
	InfoLog  *os.File
}
