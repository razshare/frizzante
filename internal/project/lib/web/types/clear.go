package types

import (
	"os"
	"path/filepath"
)

// Clear removes the app/lib/types/server directory.
func Clear() (err error) {
	dir := filepath.Join("app", "lib", "types", "server")
	err = os.RemoveAll(dir)
	return
}
