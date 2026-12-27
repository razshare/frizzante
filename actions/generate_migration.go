package actions

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func GenerateMigration(h *history.Component) (ok bool) {
	type Configuration struct {
		Sql []struct {
			Schema string `yaml:"schema"`
		} `yaml:"sql"`
	}
	dir := filepath.Join("migrate")
	var err error
	if !files.IsDirectory(filepath.Join(dir, "migrations")) {
		if err = os.MkdirAll(filepath.Join(dir, "migrations"), os.ModePerm); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	d := []byte("-- migration: down\n\n-- migration: up\n")
	now := time.Now()
	f := filepath.Join(dir, "migrations", fmt.Sprintf("%s.sql", now.Format("2006_01_02T15_04_05Z07_00")))
	if err = os.WriteFile(f, d, os.ModePerm); err != nil {
		h.Failure(err.Error())
		return
	}
	h.Success(fmt.Sprintf("migration generated at %s", f))
	ok = true
	return
}
