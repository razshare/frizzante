package actions

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func LockPackages(hst *history.Component) (ok bool) {
	var err error
	type PackageJson struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if !files.IsFile(filepath.Join("app", "package.json")) {
		hst.Failure("app/package.json not found")
		return
	}
	var d []byte
	var pkj PackageJson
	if d, err = os.ReadFile(filepath.Join("app", "package.json")); err != nil {
		hst.Failure(err.Error())
		return
	}
	if err = json.Unmarshal(d, &pkj); err != nil {
		hst.Failure(err.Error())
		return
	}
	var dev map[string]string
	if pkj.DevDependencies != nil {
		dev = map[string]string{}
		for packageName, packageVersionString := range pkj.DevDependencies {
			packageVersionString = strings.ReplaceAll(packageVersionString, "^", "")
			packageVersionString = strings.ReplaceAll(packageVersionString, ">=", "")
			packageVersionString = strings.ReplaceAll(packageVersionString, "<=", "")
			packageVersionString = strings.ReplaceAll(packageVersionString, "<", "")
			packageVersionString = strings.ReplaceAll(packageVersionString, ">", "")
			packageVersionString = strings.ReplaceAll(packageVersionString, "~", "")
			dev[packageName] = packageVersionString
		}
	}
	var prd map[string]string
	if pkj.Dependencies != nil {
		prd = map[string]string{}
		for packageName, packageVersionString := range pkj.Dependencies {
			packageVersionString = strings.ReplaceAll(packageVersionString, "^", "")
			packageVersionString = strings.ReplaceAll(packageVersionString, ">=", "")
			packageVersionString = strings.ReplaceAll(packageVersionString, "<=", "")
			packageVersionString = strings.ReplaceAll(packageVersionString, "<", "")
			packageVersionString = strings.ReplaceAll(packageVersionString, ">", "")
			packageVersionString = strings.ReplaceAll(packageVersionString, "~", "")
			prd[packageName] = packageVersionString
		}
	}
	var unk map[string]any
	if err = json.Unmarshal(d, &unk); err != nil {
		hst.Failure(err.Error())
		return
	}
	if _, exists := unk["dependencies"]; exists && prd != nil {
		unk["dependencies"] = prd
	}
	if _, exists := unk["devDependencies"]; exists && dev != nil {
		unk["devDependencies"] = dev
	}
	if d, err = json.MarshalIndent(unk, "", "    "); err != nil {
		hst.Failure(err.Error())
		return
	}
	if err = os.WriteFile(filepath.Join("app", "package.json"), d, os.ModePerm); err != nil {
		hst.Failure(err.Error())
		return
	}
	hst.Success("packages locked")
	ok = true
	return
}
