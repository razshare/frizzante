//go:build trace

package stack

import (
	"fmt"
	"runtime"
	"strings"
)

var TraceSize = 10

// Trace returns the stack trace including the file name and line number.
func Trace() string {
	var bld strings.Builder
	pts := make([]uintptr, TraceSize)
	runtime.Callers(2, pts)
	fs := runtime.CallersFrames(pts)
	for {
		f, mor := fs.Next()
		bld.WriteString(fmt.Sprintf("%s:%d\n", f.File, f.Line))
		if !mor {
			break
		}
	}
	return bld.String()
}
