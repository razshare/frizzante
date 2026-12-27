package actions

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func LockPackages(h *history.Component) (ok bool) {
	var err error
	type PackageJson struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if !files.IsFile(filepath.Join("app", "package.json")) {
		h.Failure("app/package.json not found")
		return
	}
	var d []byte
	var pkj PackageJson
	if d, err = os.ReadFile(filepath.Join("app", "package.json")); err != nil {
		h.Failure(err.Error())
		return
	}
	if err = json.Unmarshal(d, &pkj); err != nil {
		h.Failure(err.Error())
		return
	}
	var dev map[string]string
	if pkj.DevDependencies != nil {
		dev = map[string]string{}
		for nm, v := range pkj.DevDependencies {
			v = strings.ReplaceAll(v, "^", "")
			v = strings.ReplaceAll(v, ">=", "")
			v = strings.ReplaceAll(v, "<=", "")
			v = strings.ReplaceAll(v, "<", "")
			v = strings.ReplaceAll(v, ">", "")
			v = strings.ReplaceAll(v, "~", "")
			dev[nm] = v
		}
	}
	var prd map[string]string
	if pkj.Dependencies != nil {
		prd = map[string]string{}
		for nm, v := range pkj.Dependencies {
			v = strings.ReplaceAll(v, "^", "")
			v = strings.ReplaceAll(v, ">=", "")
			v = strings.ReplaceAll(v, "<=", "")
			v = strings.ReplaceAll(v, "<", "")
			v = strings.ReplaceAll(v, ">", "")
			v = strings.ReplaceAll(v, "~", "")
			prd[nm] = v
		}
	}
	var unk map[string]any
	if err = json.Unmarshal(d, &unk); err != nil {
		h.Failure(err.Error())
		return
	}
	if _, ex := unk["dependencies"]; ex && prd != nil {
		unk["dependencies"] = prd
	}
	if _, ex := unk["devDependencies"]; ex && dev != nil {
		unk["devDependencies"] = dev
	}
	if d, err = json.MarshalIndent(unk, "", "    "); err != nil {
		h.Failure(err.Error())
		return
	}
	if err = os.WriteFile(filepath.Join("app", "package.json"), d, os.ModePerm); err != nil {
		h.Failure(err.Error())
		return
	}
	h.Success("packages locked")
	ok = true
	return
}
