package actions

import (
	"embed"
	"errors"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func GenerateAirConfig(
	h *history.Component,
	efs embed.FS,
) (ok bool) {
	var d []byte
	var err error
	var cnf map[string]any
	ex := files.IsFile(".air.toml")
	if ex {
		if d, err = os.ReadFile(".air.toml"); err != nil {
			h.Failure(err.Error())
			return
		}
	} else {
		if d, err = efs.ReadFile("internal/project/.air.toml"); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	c := string(d)
	if _, err = toml.Decode(c, &cnf); err != nil {
		h.Failure(err.Error())
		return
	}
	if ex {
		if err = os.Remove(".air.toml"); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	var f *os.File
	if f, err = os.Create(filepath.Join(".air.toml")); err != nil {
		h.Failure(err.Error())
		return
	}
	defer func() {
		if cerr := f.Close(); cerr != nil {
			err = errors.Join(err, cerr)
			h.Failure(err.Error())
			return
		}
	}()
	enc := toml.NewEncoder(f)
	if err = enc.Encode(cnf); err != nil {
		h.Failure(err.Error())
		return
	}
	h.Success(".air.toml generated")
	ok = true
	return
}
