package paths

import (
	"path/filepath"
)

func Cache() (val string, err error) {
	var hom string
	if hom, err = Home(); err != nil {
		return
	}
	val = filepath.Join(hom, "cache")
	return
}
