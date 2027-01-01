package paths

import (
	"os"
	"path/filepath"
)

func Home() (val string, err error) {
	if val = os.Getenv("FRIZZANTE_HOME"); val == "" {
		var user string
		if user, err = os.UserHomeDir(); err != nil {
			return "", err
		}
		val = filepath.Join(user, ".frizzante")
	}
	return
}
